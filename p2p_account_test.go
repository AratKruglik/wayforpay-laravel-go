package wayforpay_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

const p2pIBAN = "UA213223130000026007233566001"

func TestP2PAccountSendsCorrectRequest(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"merchantAccount":   "test_merch_n1",
		"orderReference":    "ORD_P2P_001",
		"transactionStatus": "Approved",
		"reasonCode":        1100,
		"amount":            1500.00,
		"currency":          "UAH",
	}))
	transfer := wayforpay.AccountTransfer{
		OrderReference: "ORD_P2P_001", Amount: 1500, Currency: "UAH",
		IBAN: p2pIBAN, OKPO: "12345678", AccountName: "Test Receiver",
	}

	response, err := wayforpay.P2PAccount(client.Context(), transfer)
	if err != nil {
		t.Fatal(err)
	}

	if response["transactionStatus"] != "Approved" || response["reasonCode"] != int64(1100) {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "transactionType") == "P2P_ACCOUNT" &&
			at(body, "merchantAccount") == "test_merch_n1" &&
			at(body, "apiVersion") == int64(1) &&
			at(body, "orderReference") == "ORD_P2P_001" &&
			number(body, "amount") == 1500 &&
			at(body, "currency") == "UAH" &&
			at(body, "iban") == p2pIBAN &&
			at(body, "okpo") == "12345678" &&
			at(body, "accountName") == "Test Receiver" &&
			isSet(body, "merchantSignature")
	})
}

func TestP2PAccountSendsOptionalFields(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"transactionStatus": "Approved",
		"reasonCode":        1100,
	}))
	transfer := wayforpay.AccountTransfer{
		OrderReference: "ORD_P2P_002", Amount: 2000, Currency: "UAH",
		IBAN: p2pIBAN, OKPO: "12345678", AccountName: "Test Receiver",
		Description: "Payment for services", ServiceURL: "https://callback.com/webhook",
		RecipientLastName: "Doe", RecipientPhone: "+380501234567", RecipientEmail: "recipient@example.com",
	}

	if _, err := wayforpay.P2PAccount(client.Context(), transfer); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "description") == "Payment for services" &&
			at(body, "serviceUrl") == "https://callback.com/webhook" &&
			at(body, "recipientLastName") == "Doe" &&
			at(body, "recipientPhone") == "+380501234567" &&
			at(body, "recipientEmail") == "recipient@example.com"
	})
}

func TestP2PAccountReturnsErrorOnErrorResponse(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"reason":     "Duplicate order reference",
		"reasonCode": 1118,
	}))
	transfer := wayforpay.AccountTransfer{
		OrderReference: "ORD_P2P_DUP", Amount: 1000, Currency: "UAH",
		IBAN: p2pIBAN, OKPO: "12345678", AccountName: "Test Receiver",
	}

	_, err := wayforpay.P2PAccount(client.Context(), transfer)

	assertAPIError(t, err, "Duplicate order reference")
}
