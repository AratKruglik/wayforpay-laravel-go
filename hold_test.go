package wayforpay_test

import (
	"reflect"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

const holdTimeoutOutOfRange = "Hold timeout must be between 60 and 1728000 seconds." +
	" Check Transaction.HoldTimeout or WAYFORPAY_HOLD_TIMEOUT."

func holdTransaction(holdTimeout int) wayforpay.Transaction {
	return wayforpay.Transaction{
		OrderReference: "ORD_HOLD", Amount: 100, Currency: "UAH", OrderDate: 1415379863,
		Products:    []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}},
		HoldTimeout: holdTimeout,
	}
}

func saleTransaction() wayforpay.Transaction {
	return wayforpay.Transaction{
		OrderReference: "ORD_SALE", Amount: 100, Currency: "UAH", OrderDate: 1415379863,
		Products: []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}},
	}
}

func testCard() wayforpay.Card {
	return wayforpay.Card{Number: "4111111111111111", ExpMonth: "12", ExpYear: "25", CVV: "123"}
}

func TestHoldChargeSendsCorrectRequest(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, waitingAuthResponse())
	card := testCard()
	card.Holder = "John Doe"

	response, err := wayforpay.HoldCharge(client.Context(), holdTransaction(604800), card, "")
	if err != nil {
		t.Fatal(err)
	}

	if response["transactionStatus"] != "WaitingAuthComplete" {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "transactionType") == "CHARGE" &&
			at(body, "merchantTransactionType") == "AUTH" &&
			at(body, "merchantTransactionSecureType") == "AUTO" &&
			at(body, "holdTimeout") == int64(604800) &&
			at(body, "apiVersion") == int64(1) &&
			at(body, "card") == "4111111111111111" &&
			at(body, "expMonth") == "12" &&
			at(body, "expYear") == "25" &&
			at(body, "cardCvv") == "123" &&
			isSet(body, "merchantSignature")
	})
}

func TestHoldChargeFallsBackToConfigDefaultHoldTimeoutWhenTransactionHasNone(t *testing.T) {
	client, fake := fakeServer(t, map[string]string{"WAYFORPAY_HOLD_TIMEOUT": "86400"}, apiPattern, waitingAuthResponse())

	if _, err := wayforpay.HoldCharge(client.Context(), holdTransaction(0), testCard(), ""); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return at(sentBody(r), "holdTimeout") == int64(86400)
	})
}

func TestHoldChargeTransactionHoldTimeoutWinsOverConfigDefault(t *testing.T) {
	client, fake := fakeServer(t, map[string]string{"WAYFORPAY_HOLD_TIMEOUT": "86400"}, apiPattern, waitingAuthResponse())

	if _, err := wayforpay.HoldCharge(client.Context(), holdTransaction(3600), testCard(), ""); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return at(sentBody(r), "holdTimeout") == int64(3600)
	})
}

func TestOutOfRangeConfigDefaultHoldTimeoutReturnsArgumentErrorAtCallTime(t *testing.T) {
	client, _ := fakeServer(t, map[string]string{"WAYFORPAY_HOLD_TIMEOUT": "30"}, apiPattern, waitingAuthResponse())

	_, err := wayforpay.HoldCharge(client.Context(), holdTransaction(0), testCard(), "")

	assertArgumentError(t, err, holdTimeoutOutOfRange)
}

func TestConfigDefaultHoldTimeoutDoesNotBreakPlainPurchaseChargeOrCreateInvoice(t *testing.T) {
	client, _ := fakeServer(t, map[string]string{"WAYFORPAY_HOLD_TIMEOUT": "86400"}, apiPattern, approvedResponse())

	if _, err := wayforpay.Charge(client.Context(), saleTransaction(), testCard(), ""); err != nil {
		t.Errorf("Charge: %v", err)
	}
	if _, err := wayforpay.CreateInvoice(client.Context(), saleTransaction(), ""); err != nil {
		t.Errorf("CreateInvoice: %v", err)
	}
	if _, err := wayforpay.PurchaseFormData(client.Context(), saleTransaction(), wayforpay.URLs{}); err != nil {
		t.Errorf("PurchaseFormData: %v", err)
	}
	if _, err := wayforpay.Purchase(client.Context(), saleTransaction(), wayforpay.URLs{}); err != nil {
		t.Errorf("Purchase: %v", err)
	}
}

func TestChargeFailsWhenTransactionCarriesHoldTimeout(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, approvedResponse())

	_, err := wayforpay.Charge(client.Context(), holdTransaction(604800), testCard(), "")

	assertArgumentError(t, err, holdTimeoutNotAllowed)
}

func TestCreateInvoiceFailsWhenTransactionCarriesHoldTimeout(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, approvedResponse())

	_, err := wayforpay.CreateInvoice(client.Context(), holdTransaction(604800), "")

	assertArgumentError(t, err, holdTimeoutNotAllowed)
}

func TestRegressionChargeWithoutHoldTimeoutStillSendsMerchantTransactionTypeSALEAndNoHoldTimeoutKey(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	if _, err := wayforpay.Charge(client.Context(), saleTransaction(), testCard(), ""); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "merchantTransactionType") == "SALE" && !hasKey(body, "holdTimeout")
	})
}

func TestSettleWithProductsSendsProductNameProductPriceAndProductCount(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())
	products := []wayforpay.Product{{Name: "Item A", Price: 30, Count: 1}, {Name: "Item B", Price: 30, Count: 1}}

	if _, err := wayforpay.Settle(client.Context(), "ORD_AUTH", 60, "UAH", products); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return reflect.DeepEqual(at(body, "productName"), []any{"Item A", "Item B"}) &&
			reflect.DeepEqual(numberList(at(body, "productPrice")), []float64{30, 30}) &&
			reflect.DeepEqual(numberList(at(body, "productCount")), []float64{1, 1})
	})
}

func TestSettleWithoutProductsArgumentDoesNotSendProductKeysAtAll(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	if _, err := wayforpay.Settle(client.Context(), "ORD_AUTH", 60, "UAH", nil); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return !hasKey(body, "productName") && !hasKey(body, "productPrice") && !hasKey(body, "productCount")
	})
}

func TestSettleWithEmptyProductsArrayBehavesAsNull(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	if _, err := wayforpay.Settle(client.Context(), "ORD_AUTH", 60, "UAH", []wayforpay.Product{}); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return !hasKey(sentBody(r), "productName")
	})
}

func TestSettleSendsPartialAmountExactlyAsGiven(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	if _, err := wayforpay.Settle(client.Context(), "ORD_AUTH", 60, "UAH", nil); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return number(sentBody(r), "amount") == 60
	})
}

func TestCancelHoldSendsTransactionTypeREFUNDWithDefaultComment(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"transactionStatus": "Refunded",
		"reasonCode":        1100,
	}))

	if _, err := wayforpay.CancelHold(client.Context(), "ORD_AUTH", 100, "UAH", ""); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "transactionType") == "REFUND" && at(body, "comment") == "Hold cancelled"
	})
}

func assertSettleIsPending(t *testing.T, status string, code int) {
	t.Helper()
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"transactionStatus": status,
		"reasonCode":        code,
	}))

	response, err := wayforpay.Settle(client.Context(), "ORD_AUTH", 60, "UAH", nil)
	if err != nil {
		t.Fatal(err)
	}

	if response["reasonCode"] != int64(code) {
		t.Fatalf("response = %#v", response)
	}
}

func TestReasonCode5100DoesNotFailFromParseResponse(t *testing.T) {
	assertSettleIsPending(t, "WaitingAuthComplete", 5100)
}

func TestReasonCode5105DoesNotFailFromParseResponse(t *testing.T) {
	assertSettleIsPending(t, "WaitingAuthComplete", 5105)
}

func TestReasonCode1131DoesNotFailFromParseResponse(t *testing.T) {
	assertSettleIsPending(t, "InProcessing", 1131)
}

func TestAGenuineDecline1101StillReturnsAPIError(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"reason":     "Declined by issuer",
		"reasonCode": 1101,
	}))

	_, err := wayforpay.Settle(client.Context(), "ORD_AUTH", 60, "UAH", nil)

	assertAPIError(t, err, "Declined by issuer")
}
