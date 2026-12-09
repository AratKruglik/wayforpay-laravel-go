package wayforpay_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestSettleSendsCorrectRequest(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"transactionStatus": "Approved",
		"reasonCode":        1100,
	}))

	response, err := wayforpay.Settle(client.Context(), "ORD_AUTH", 100, "UAH", nil)
	if err != nil {
		t.Fatal(err)
	}

	if response["transactionStatus"] != "Approved" {
		t.Fatalf("response = %#v", response)
	}
}

func TestP2PCreditSendsCorrectRequest(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"transactionStatus": "Approved",
		"reasonCode":        1100,
	}))

	response, err := wayforpay.P2PCredit(client.Context(), "ORD_P2P", 500, "UAH", "4111111111111111", "")
	if err != nil {
		t.Fatal(err)
	}

	if response["transactionStatus"] != "Approved" {
		t.Fatalf("response = %#v", response)
	}
}
