package wayforpay_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestPackageFunctionsReachTheRegisteredService(t *testing.T) {
	client, fake := fakeServer(t, map[string]string{"WAYFORPAY_MERCHANT_ACCOUNT": "registered_merch"}, apiPattern,
		httpclienttest.NewSequence(
			httpclienttest.JSON(map[string]any{"transactionStatus": "WaitingAuthComplete", "reasonCode": 5105}),
			httpclienttest.JSON(map[string]any{"transactionStatus": "Refunded", "reasonCode": 1100}),
			httpclienttest.JSON(map[string]any{"REASONCODE": 1100, "REASON": "Ok", "RATESDATE": 1519115604, "RATES": map[string]any{"USD": 26.45}}),
		))
	ctx := client.Context()

	tx := wayforpay.Transaction{
		OrderReference: "ORD_FN_HOLDCHARGE", Amount: 10, Currency: "UAH", OrderDate: 1700000000, HoldTimeout: 604800,
		Products: []wayforpay.Product{{Name: "Test Item", Price: 10, Count: 1}},
	}
	card := wayforpay.Card{Number: "4111111111111111", ExpMonth: "12", ExpYear: "25", CVV: "123"}

	held, err := wayforpay.HoldCharge(ctx, tx, card, "")
	if err != nil {
		t.Fatal(err)
	}
	if held["transactionStatus"] != "WaitingAuthComplete" {
		t.Errorf("HoldCharge response = %#v", held)
	}

	cancelled, err := wayforpay.CancelHold(ctx, "ORD_FN_CANCEL", 100, "UAH", "")
	if err != nil {
		t.Fatal(err)
	}
	if cancelled["transactionStatus"] != "Refunded" {
		t.Errorf("CancelHold response = %#v", cancelled)
	}

	rates, err := wayforpay.CurrencyRates(ctx, 1519885604, "")
	if err != nil {
		t.Fatal(err)
	}
	if rates.Date != 1519115604 || len(rates.ByCurrency) != 1 || rates.ByCurrency["USD"] != 26.45 {
		t.Errorf("CurrencyRates = %#v", rates)
	}

	html, err := wayforpay.Purchase(ctx, formTransaction("ORD_FN", 0), wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<form id="wayforpay_form"`, `action="https://secure.wayforpay.com/pay"`, `name="merchantAccount" value="registered_merch"`} {
		if !strings.Contains(html, want) {
			t.Errorf("Purchase html lacks %s", want)
		}
	}
	holdHTML, err := wayforpay.Hold(ctx, formTransaction("ORD_FN_HOLD", 604800), wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(holdHTML, `name="merchantTransactionType" value="AUTH"`) {
		t.Errorf("Hold html lacks the AUTH input")
	}
	holdForm, err := wayforpay.HoldFormData(ctx, formTransaction("ORD_FN_HOLD_FORM", 604800), wayforpay.URLs{})
	if err != nil {
		t.Fatal(err)
	}
	if kind, _ := formField(holdForm, "merchantTransactionType"); kind != "AUTH" {
		t.Errorf("HoldFormData merchantTransactionType = %v", kind)
	}
	if timeout, _ := formField(holdForm, "holdTimeout"); timeout != int64(604800) {
		t.Errorf("HoldFormData holdTimeout = %#v", timeout)
	}

	fake.AssertSentCount(3)
	for _, r := range fake.Sent() {
		if at(sentBody(r), "merchantAccount") != "registered_merch" {
			t.Errorf("request %s sent with merchant account %v, want the registered one", r.Body, at(sentBody(r), "merchantAccount"))
		}
	}
}
