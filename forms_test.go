package wayforpay_test

import (
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"strings"
	"testing"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func formTransaction(reference string, holdTimeout int) wayforpay.Transaction {
	return wayforpay.Transaction{
		OrderReference: reference,
		Amount:         100,
		Currency:       "UAH",
		OrderDate:      1415379863,
		HoldTimeout:    holdTimeout,
		Products:       []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}},
	}
}

func formField(form wayforpay.Form, name string) (any, bool) {
	for _, field := range form {
		if field.Name == name {
			return field.Value, true
		}
	}
	return nil, false
}

func TestHoldFormDataContainsMerchantTransactionTypeAUTHAndHoldTimeout(t *testing.T) {
	form, err := wayforpay.HoldFormData(newApp(t, fullEnv).Context(), formTransaction("ORD_HOLD", 604800), wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := formField(form, "merchantTransactionType"); v != "AUTH" {
		t.Errorf("merchantTransactionType = %v", v)
	}
	if v, _ := formField(form, "holdTimeout"); v != int64(604800) {
		t.Errorf("holdTimeout = %#v", v)
	}
}

func TestHoldReturnsHTMLContainingHiddenInputForMerchantTransactionTypeAUTH(t *testing.T) {
	html, err := wayforpay.Hold(newApp(t, fullEnv).Context(), formTransaction("ORD_HOLD", 604800), wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, `<input type="hidden" name="merchantTransactionType" value="AUTH" />`) {
		t.Errorf("html lacks the AUTH input:\n%s", html)
	}
}

func TestHoldFormSignatureEqualsPurchaseFormSignatureOnAnEquivalentNonHoldTransaction(t *testing.T) {
	ctx := newApp(t, fullEnv).Context()
	hold, err := wayforpay.HoldFormData(ctx, formTransaction("ORD_HOLD", 604800), wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	purchase, err := wayforpay.PurchaseFormData(ctx, formTransaction("ORD_HOLD", 0), wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	holdSignature, _ := formField(hold, "merchantSignature")
	purchaseSignature, _ := formField(purchase, "merchantSignature")
	if holdSignature != purchaseSignature {
		t.Errorf("signatures differ: %v and %v", holdSignature, purchaseSignature)
	}
	if _, ok := formField(purchase, "merchantTransactionType"); ok {
		t.Error("purchase form has merchantTransactionType")
	}
}

func TestPurchaseFormDataFailsWhenTransactionCarriesHoldTimeout(t *testing.T) {
	_, err := wayforpay.PurchaseFormData(newApp(t, fullEnv).Context(), formTransaction("ORD_HOLD", 604800), wayforpay.URLs{})
	assertArgumentError(t, err, holdTimeoutNotAllowed)
}

func TestPurchaseFailsWhenTransactionCarriesHoldTimeout(t *testing.T) {
	_, err := wayforpay.Purchase(newApp(t, fullEnv).Context(), formTransaction("ORD_HOLD", 604800), wayforpay.URLs{})
	assertArgumentError(t, err, holdTimeoutNotAllowed)
}

func TestRegressionPurchaseFormDataContainsNoMerchantTransactionTypeKey(t *testing.T) {
	form, err := wayforpay.PurchaseFormData(newApp(t, fullEnv).Context(), formTransaction("ORD_SALE", 0), wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := formField(form, "merchantTransactionType"); ok {
		t.Error("purchase form has merchantTransactionType")
	}
}

func TestVerifyFormDataContainsReturnURLServiceURLZeroAmountAndLookupCard(t *testing.T) {
	urls := wayforpay.URLs{Return: "https://shop.example.com/return", Service: "https://shop.example.com/service"}
	form, err := wayforpay.VerifyFormData(newApp(t, fullEnv).Context(), "ORD_VERIFY_1", urls, "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"returnUrl":     urls.Return,
		"serviceUrl":    urls.Service,
		"amount":        int64(0),
		"paymentSystem": "lookupCard",
	}
	for name, value := range want {
		if got, _ := formField(form, name); got != value {
			t.Errorf("%s = %#v, want %#v", name, got, value)
		}
	}
	if _, ok := formField(form, "merchantSignature"); !ok {
		t.Error("form lacks merchantSignature")
	}
}

func TestVerifyFormDataWithoutServiceURLOmitsTheKey(t *testing.T) {
	form, err := wayforpay.VerifyFormData(newApp(t, fullEnv).Context(), "ORD_VERIFY_NO_SERVICE",
		wayforpay.URLs{Return: "https://shop.example.com/return"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := formField(form, "serviceUrl"); ok {
		t.Error("form has serviceUrl")
	}
}

func TestVerifyFormDataMerchantSignatureIsUnaffectedByReturnURLAndServiceURL(t *testing.T) {
	urls := wayforpay.URLs{Return: "https://shop.example.com/return", Service: "https://shop.example.com/service"}
	form, err := wayforpay.VerifyFormData(newApp(t, fullEnv).Context(), "ORD_VERIFY_SIG", urls, "")
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(md5.New, []byte(secret))
	mac.Write([]byte("test_merch_n1;www.market.ua;ORD_VERIFY_SIG;0;UAH"))
	if got, _ := formField(form, "merchantSignature"); got != hex.EncodeToString(mac.Sum(nil)) {
		t.Errorf("merchantSignature = %v", got)
	}
}

func TestVerifyRendersHTMLFormPostingToTheVerifyEndpointNotPay(t *testing.T) {
	html, err := wayforpay.Verify(newApp(t, fullEnv).Context(), "ORD_VERIFY_HTML",
		wayforpay.URLs{Return: "https://shop.example.com/return"}, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`action="https://secure.wayforpay.com/verify"`, `name="paymentSystem" value="lookupCard"`} {
		if !strings.Contains(html, want) {
			t.Errorf("html lacks %s", want)
		}
	}
	if strings.Contains(html, `action="https://secure.wayforpay.com/pay"`) {
		t.Error("html posts to the pay endpoint")
	}
}

func TestVerifyRequiresAReturnURL(t *testing.T) {
	_, err := wayforpay.VerifyFormData(newApp(t, fullEnv).Context(), "ORD_VERIFY", wayforpay.URLs{}, "")
	assertArgumentError(t, err, "Invalid returnUrl: must be a valid HTTP/HTTPS URL")
}

func TestFormMarshalsInFieldOrder(t *testing.T) {
	form := wayforpay.Form{{Name: "b", Value: "x/y"}, {Name: "a", Value: []any{int64(1), 2.5}}}
	got, err := form.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"b":"x\/y","a":[1,2.5]}`; string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestPurchaseFormDataKeepsTheTransactionsOrderTimeoutAndPaymentSystem(t *testing.T) {
	tx := formTransaction("ORD_OPTIONS", 0)
	tx.OrderTimeout = 600
	tx.DefaultPaymentSystem = "privat24"
	form, err := wayforpay.PurchaseFormData(newApp(t, fullEnv).Context(), tx, wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := formField(form, "orderTimeout"); got != int64(600) {
		t.Errorf("orderTimeout = %#v, want 600", got)
	}
	if got, _ := formField(form, "defaultPaymentSystem"); got != "privat24" {
		t.Errorf("defaultPaymentSystem = %#v, want privat24", got)
	}
}
