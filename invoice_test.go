package wayforpay_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestCreateInvoiceSendsCorrectRequest(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"invoiceUrl": "http://pay.com",
		"reasonCode": 1100,
	}))
	tx := wayforpay.Transaction{
		OrderReference: "INV1", Amount: 100, Currency: "UAH", OrderDate: 123456,
		Products: []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}},
	}

	response, err := wayforpay.CreateInvoice(client.Context(), tx, "")
	if err != nil {
		t.Fatal(err)
	}

	if response["invoiceUrl"] != "http://pay.com" {
		t.Fatalf("response = %#v", response)
	}
}

func TestRemoveInvoiceSendsCorrectRequest(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"reason":     "Removed",
		"reasonCode": 1100,
	}))

	response, err := wayforpay.RemoveInvoice(client.Context(), "INV1")
	if err != nil {
		t.Fatal(err)
	}

	if response["reason"] != "Removed" {
		t.Fatalf("response = %#v", response)
	}
}
