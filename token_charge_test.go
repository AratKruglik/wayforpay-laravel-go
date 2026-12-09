package wayforpay_test

import (
	"testing"

	"go.laravel.com/eventtest"
	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func tokenSaleTransaction() wayforpay.Transaction {
	return wayforpay.Transaction{
		OrderReference: "ORD_TOKEN_SALE", Amount: 100, Currency: "UAH", OrderDate: 1415379863,
		Products: []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}},
	}
}

func tokenHoldTransaction(holdTimeout int) wayforpay.Transaction {
	return wayforpay.Transaction{
		OrderReference: "ORD_TOKEN_HOLD", Amount: 100, Currency: "UAH", OrderDate: 1415379863,
		Products:    []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}},
		HoldTimeout: holdTimeout,
	}
}

func TestChargeWithTokenSendsCorrectRequestWithoutCardFields(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	response, err := wayforpay.ChargeWithToken(client.Context(), tokenSaleTransaction(), wayforpay.CardToken{RecToken: tokenValue}, "")
	if err != nil {
		t.Fatal(err)
	}

	if response["transactionStatus"] != "Approved" {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "transactionType") == "CHARGE" &&
			at(body, "merchantTransactionType") == "SALE" &&
			at(body, "merchantTransactionSecureType") == "AUTO" &&
			at(body, "apiVersion") == int64(1) &&
			at(body, "recToken") == tokenValue &&
			!hasKey(body, "card") &&
			!hasKey(body, "expMonth") &&
			!hasKey(body, "expYear") &&
			!hasKey(body, "cardCvv") &&
			!hasKey(body, "cardHolder") &&
			isSet(body, "merchantSignature")
	})
}

func TestChargeWithTokenFailsWhenTransactionCarriesHoldTimeout(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	_, err := wayforpay.ChargeWithToken(client.Context(), tokenHoldTransaction(604800), wayforpay.CardToken{RecToken: tokenValue}, "")

	assertArgumentError(t, err, holdTimeoutNotAllowed)
	fake.AssertNothingSent()
}

func TestHoldChargeWithTokenSendsCorrectRequestWithAUTHAndHoldTimeoutFromTransaction(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, waitingAuthResponse())

	response, err := wayforpay.HoldChargeWithToken(client.Context(), tokenHoldTransaction(604800), wayforpay.CardToken{RecToken: tokenValue}, "")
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
			at(body, "recToken") == tokenValue &&
			!hasKey(body, "card")
	})
}

func TestHoldChargeWithTokenFallsBackToConfigDefaultHoldTimeoutWhenTransactionHasNone(t *testing.T) {
	client, fake := fakeServer(t, map[string]string{"WAYFORPAY_HOLD_TIMEOUT": "86400"}, apiPattern, waitingAuthResponse())

	_, err := wayforpay.HoldChargeWithToken(client.Context(), tokenHoldTransaction(0), wayforpay.CardToken{RecToken: tokenValue}, "")
	if err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return at(sentBody(r), "holdTimeout") == int64(86400)
	})
}

func TestChargeWithTokenReturnsAPIErrorOnDecline(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"reason":     "Declined by issuer",
		"reasonCode": 1101,
	}))

	_, err := wayforpay.ChargeWithToken(client.Context(), tokenSaleTransaction(), wayforpay.CardToken{RecToken: tokenValue}, "")

	assertAPIError(t, err, "Declined by issuer")
}

func TestHoldChargeWithTokenDoesNotFailOnPendingReasonCode5105(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, waitingAuthResponse())

	response, err := wayforpay.HoldChargeWithToken(client.Context(), tokenHoldTransaction(604800), wayforpay.CardToken{RecToken: tokenValue}, "")
	if err != nil {
		t.Fatal(err)
	}

	if response["reasonCode"] != int64(5105) {
		t.Fatalf("response = %#v", response)
	}
}

func TestCardTokenRejectsEmptyTokenBeforeAnyNetworkCall(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	_, err := wayforpay.ChargeWithToken(client.Context(), tokenSaleTransaction(), wayforpay.CardToken{}, "")

	assertArgumentError(t, err, "Card token cannot be empty")
	fake.AssertNothingSent()
}

func TestCardTokenRejectsInvalidCharactersBeforeAnyNetworkCall(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	_, err := wayforpay.ChargeWithToken(client.Context(), tokenSaleTransaction(), wayforpay.CardToken{RecToken: "invalid token!"}, "")

	assertArgumentError(t, err, "Card token contains invalid characters")
	fake.AssertNothingSent()
}

func TestWebhookPayloadCarryingRecTokenReachesCallbackReceivedUnchanged(t *testing.T) {
	client := newApp(t, fullEnv)
	dispatched := eventtest.New(client)
	data := approvedWebhook("ORD_TOKEN_WEBHOOK")
	data["amount"] = "100.00"
	data = signedWebhook(secret, data)
	data["recToken"] = "550e8400-e29b-41d4-a716-446655440000"

	ack, err := wayforpay.HandleWebhook(client.Context(), data)

	if err != nil {
		t.Fatal(err)
	}
	if ack.OrderReference != "ORD_TOKEN_WEBHOOK" {
		t.Errorf("orderReference = %s", ack.OrderReference)
	}
	dispatched.AssertDispatched(func(e wayforpay.CallbackReceived) bool {
		return e.Data["recToken"] == "550e8400-e29b-41d4-a716-446655440000"
	})
}
