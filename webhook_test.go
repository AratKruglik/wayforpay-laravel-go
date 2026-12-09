package wayforpay_test

import (
	"encoding/json"
	"errors"
	"maps"
	"testing"

	"go.laravel.com/eventtest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func validWebhook() map[string]any {
	data := approvedWebhook("ORD123")
	data["amount"] = "100.00"
	return signedWebhook(secret, data)
}

func assertSignedAck(t *testing.T, ack wayforpay.Acknowledgment) {
	t.Helper()
	if want := wayforpay.ResponseSignature(secret, ack.OrderReference, "accept", ack.Time); ack.Signature != want {
		t.Errorf("signature = %s, want %s", ack.Signature, want)
	}
}

func TestWebhookProcessesValidSignatureAndDispatchesEvent(t *testing.T) {
	client := newApp(t, fullEnv)
	dispatched := eventtest.New(client)

	ack, err := wayforpay.HandleWebhook(client.Context(), validWebhook())

	if err != nil {
		t.Fatal(err)
	}
	if ack.OrderReference != "ORD123" || ack.Status != "accept" || ack.Time == 0 || ack.Signature == "" {
		t.Errorf("ack = %+v", ack)
	}
	dispatched.AssertDispatched(func(e wayforpay.CallbackReceived) bool {
		return e.Data["orderReference"] == "ORD123" && e.Data["transactionStatus"] == "Approved"
	})
}

func TestWebhookFailsSignatureMismatchForInvalidSignature(t *testing.T) {
	data := map[string]any{
		"merchantAccount":   "test_merch_n1",
		"orderReference":    "ORD123",
		"amount":            "100.00",
		"currency":          "UAH",
		"transactionStatus": "Approved",
		"merchantSignature": "invalid_signature_here",
	}

	_, err := wayforpay.HandleWebhook(newApp(t, fullEnv).Context(), data)

	if !errors.Is(err, wayforpay.ErrSignatureMismatch) || err.Error() != "Invalid webhook signature" {
		t.Fatalf("err = %v, want ErrSignatureMismatch", err)
	}
}

func TestWebhookFailsForMissingOrEmptyRequiredField(t *testing.T) {
	full := map[string]any{
		"merchantAccount":   "test_merch_n1",
		"orderReference":    "ORD123",
		"transactionStatus": "Approved",
		"merchantSignature": "some_signature",
	}
	for _, field := range []string{"merchantAccount", "orderReference", "transactionStatus", "merchantSignature"} {
		t.Run("missing "+field, func(t *testing.T) {
			data := maps.Clone(full)
			delete(data, field)
			_, err := wayforpay.HandleWebhook(newApp(t, fullEnv).Context(), data)
			assertAPIError(t, err, "Missing required webhook field: "+field)
		})
	}
	t.Run("empty merchantAccount", func(t *testing.T) {
		data := maps.Clone(full)
		data["merchantAccount"] = ""
		_, err := wayforpay.HandleWebhook(newApp(t, fullEnv).Context(), data)
		assertAPIError(t, err, "Missing required webhook field: merchantAccount")
	})
}

func TestWebhookResponseContainsValidSignature(t *testing.T) {
	ack, err := wayforpay.HandleWebhook(newApp(t, fullEnv).Context(), validWebhook())
	if err != nil {
		t.Fatal(err)
	}
	assertSignedAck(t, ack)
}

func TestWebhookAcceptsWaitingAuthCompleteStatusAndDispatchesEventCarryingIt(t *testing.T) {
	client := newApp(t, fullEnv)
	dispatched := eventtest.New(client)
	data := approvedWebhook("ORD_HOLD")
	data["amount"] = "100.00"
	data["transactionStatus"] = "WaitingAuthComplete"
	data["reasonCode"] = "5105"

	ack, err := wayforpay.HandleWebhook(client.Context(), signedWebhook(secret, data))

	if err != nil {
		t.Fatal(err)
	}
	if ack.OrderReference != "ORD_HOLD" {
		t.Errorf("orderReference = %s", ack.OrderReference)
	}
	dispatched.AssertDispatched(func(e wayforpay.CallbackReceived) bool {
		return e.Data["transactionStatus"] == "WaitingAuthComplete"
	})
}

func TestWebhookHandlesOptionalFieldsGracefully(t *testing.T) {
	client := newApp(t, fullEnv)
	dispatched := eventtest.New(client)
	data := signedWebhook(secret, map[string]any{
		"merchantAccount":   "test_merch_n1",
		"orderReference":    "ORD123",
		"transactionStatus": "Approved",
	})

	ack, err := wayforpay.HandleWebhook(client.Context(), data)

	if err != nil {
		t.Fatal(err)
	}
	if ack.OrderReference != "ORD123" || ack.Status != "accept" {
		t.Errorf("ack = %+v", ack)
	}
	dispatched.AssertDispatchedTimes[wayforpay.CallbackReceived](1)
}

func webhookJSON(t *testing.T, data map[string]any) []byte {
	t.Helper()
	body, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestHandleWebhookRequestDecodesAJSONBodyThatArrivedMangledAsAFormFieldName(t *testing.T) {
	client := newApp(t, fullEnv)
	data := approvedWebhook("ORD_MANGLED")
	data["amount"] = 1.5
	body := webhookJSON(t, signedWebhook(secret, data))

	mangled := client.PostBody(webhookPath, "application/x-www-form-urlencoded", body).AssertOK()
	proper := client.PostBody(webhookPath, "application/json", body).AssertOK()

	got, want := decodedBody(t, mangled), decodedBody(t, proper)
	for _, key := range []string{"orderReference", "status"} {
		g, _ := got.Get(key)
		w, _ := want.Get(key)
		if g != w {
			t.Errorf("%s = %v from the mangled form, %v from JSON", key, g, w)
		}
	}
	if ref, _ := got.Get("orderReference"); ref != "ORD_MANGLED" {
		t.Errorf("orderReference = %v", ref)
	}
	assertSignedResponse(t, got)
}

func assertSignedResponse(t *testing.T, body interface{ Get(string) (any, bool) }) {
	t.Helper()
	ref, _ := body.Get("orderReference")
	status, _ := body.Get("status")
	time, _ := body.Get("time")
	signature, _ := body.Get("signature")
	refText, _ := ref.(string)
	seconds, _ := time.(int64)
	if status != "accept" || signature != wayforpay.ResponseSignature(secret, refText, "accept", seconds) {
		t.Errorf("status %v, signature %v does not sign %q at %d", status, signature, refText, seconds)
	}
}

func TestWebhookControllerAcceptsAJSONBodyWithNoJSONContentTypeAndReturnsTheSignedAcceptResponse(t *testing.T) {
	client := newApp(t, fullEnv)
	data := approvedWebhook("ORD_CONTROLLER_MANGLED")
	data["amount"] = 1.5

	res := client.PostBody(webhookPath, "text/plain", webhookJSON(t, signedWebhook(secret, data))).AssertOK()

	body := decodedBody(t, res)
	if ref, _ := body.Get("orderReference"); ref != "ORD_CONTROLLER_MANGLED" {
		t.Errorf("orderReference = %v", ref)
	}
	assertSignedResponse(t, body)
}

func TestWebhookControllerReturns400Not500ForANonScalarRequiredWebhookField(t *testing.T) {
	client := newApp(t, fullEnv)

	res := client.PostJSON(webhookPath, map[string]any{
		"merchantAccount":   "x",
		"orderReference":    "y",
		"transactionStatus": "z",
		"merchantSignature": []string{"a"},
	})

	res.AssertStatus(400)
	if res.Body != `{"status":"error","message":"Missing required webhook field: merchantSignature"}` {
		t.Errorf("body = %s", res.Body)
	}
}

func TestWebhookControllerAcceptsNumericOrderReferenceAndTransactionStatusWithAValidSignature(t *testing.T) {
	client := newApp(t, fullEnv)
	data := approvedWebhook("")
	data["orderReference"] = 12345
	data["amount"] = "100.00"
	data["transactionStatus"] = 1100

	res := client.PostJSON(webhookPath, signedWebhook(secret, data)).AssertOK()

	body := decodedBody(t, res)
	if ref, _ := body.Get("orderReference"); ref != "12345" {
		t.Errorf("orderReference = %#v", ref)
	}
	assertSignedResponse(t, body)
}
