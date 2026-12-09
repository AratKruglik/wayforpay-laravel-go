package wayforpay_test

import (
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"maps"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/eventtest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

func signedWebhook(key string, data map[string]any) map[string]any {
	fields := []string{"merchantAccount", "orderReference", "amount", "currency", "authCode", "cardPan", "transactionStatus", "reasonCode"}
	values := make([]any, len(fields))
	for i, field := range fields {
		values[i] = data[field]
	}
	data["merchantSignature"] = hmacHex(key, wire.Join(";", values))
	return data
}

func approvedWebhook(orderReference string) map[string]any {
	return map[string]any{
		"merchantAccount":   "test_merch_n1",
		"orderReference":    orderReference,
		"amount":            "1.5",
		"currency":          "UAH",
		"authCode":          "123456",
		"cardPan":           "4111****1111",
		"transactionStatus": "Approved",
		"reasonCode":        "1100",
	}
}

func TestFormSignatureCannotPassAsAWebhook(t *testing.T) {
	client := newApp(t, fullEnv)
	dispatched := eventtest.New(client)
	tx := wayforpay.Transaction{
		OrderReference: "ORD-ATTACKER-1",
		Amount:         1,
		Currency:       "UAH",
		OrderDate:      1700000000,
		Products:       []wayforpay.Product{{Name: "x;ORD-VICTIM-7;1500;UAH;;;Approved;1100", Price: 1, Count: 1}},
	}
	form, err := wayforpay.PurchaseFormData(client.Context(), tx, wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	signature, _ := formField(form, "merchantSignature")
	header := []string{"test_merch_n1", "www.market.ua", "ORD-ATTACKER-1", "1700000000", "1", "UAH"}
	forged := map[string]any{
		"merchantAccount":   strings.Join(header, ";") + ";x",
		"orderReference":    "ORD-VICTIM-7",
		"amount":            int64(1500),
		"currency":          "UAH",
		"authCode":          "",
		"cardPan":           "",
		"transactionStatus": "Approved",
		"reasonCode":        "1100;1;1",
		"merchantSignature": signature,
	}
	if !wayforpay.VerifiesAsServiceURL(secret, forged) {
		t.Fatal("the forged payload does not reproduce the form signature, so this test proves nothing")
	}

	_, err = wayforpay.HandleWebhook(client.Context(), forged)

	if !errors.Is(err, wayforpay.ErrSignatureMismatch) {
		t.Fatalf("err = %v, want ErrSignatureMismatch", err)
	}
	dispatched.AssertNothingDispatched()
}

func TestOrderReferenceMayContainASemicolon(t *testing.T) {
	client := newApp(t, fullEnv)
	dispatched := eventtest.New(client)

	ack, err := wayforpay.HandleWebhook(client.Context(), signedWebhook(secret, approvedWebhook("A;B")))

	if err != nil {
		t.Fatal(err)
	}
	if ack.OrderReference != "A;B" || ack.Status != "accept" {
		t.Errorf("ack = %+v", ack)
	}
	dispatched.AssertDispatchedTimes[wayforpay.CallbackReceived](1)
}

func TestBlankSecretRejectsEveryWebhook(t *testing.T) {
	env := maps.Clone(fullEnv)
	env["WAYFORPAY_SECRET_KEY"] = "  "
	client := newApp(t, env)

	_, err := wayforpay.HandleWebhook(client.Context(), signedWebhook("  ", approvedWebhook("ORD-1")))

	if !errors.Is(err, wayforpay.ErrSignatureMismatch) {
		t.Fatalf("err = %v, want ErrSignatureMismatch", err)
	}
	client.PostJSON(webhookPath, signedWebhook("  ", approvedWebhook("ORD-1"))).AssertStatus(403)
}

func TestWebhookRequestWithConsumedMultipartBodyIsMissingFields(t *testing.T) {
	client := newApp(t, fullEnv)
	r := httptest.NewRequest("POST", webhookPath, strings.NewReader("")).WithContext(client.Context())
	r.Header.Set("Content-Type", "multipart/form-data; boundary=x")

	_, err := wayforpay.HandleWebhookRequest(r)

	var apiErr *wayforpay.APIError
	if !errors.As(err, &apiErr) || apiErr.Message != "Missing required webhook field: merchantAccount" {
		t.Fatalf("err = %v, want APIError about merchantAccount", err)
	}
}

func hmacHex(key, message string) string {
	mac := hmac.New(md5.New, []byte(key))
	mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}
