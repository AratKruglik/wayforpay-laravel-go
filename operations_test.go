package wayforpay_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestCheckStatusReturnsCorrectData(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"reasonCode":        1100,
		"transactionStatus": "Approved",
	}))

	response, err := wayforpay.CheckStatus(client.Context(), "ORD1")
	if err != nil {
		t.Fatal(err)
	}

	if response["transactionStatus"] != "Approved" || response["reasonCode"] != int64(1100) {
		t.Fatalf("response = %#v", response)
	}
}

func TestRefundSendsCorrectRequest(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{
		"transactionStatus": "Refunded",
		"reasonCode":        1100,
	}))

	response, err := wayforpay.Refund(client.Context(), "ORD1", 50, "UAH", "Return")
	if err != nil {
		t.Fatal(err)
	}

	if response["transactionStatus"] != "Refunded" {
		t.Fatalf("response = %#v", response)
	}
}

func TestPurchaseReturnsHTMLFormThatAutoSubmits(t *testing.T) {
	tx := wayforpay.Transaction{OrderReference: "ORD1", Amount: 100, Currency: "UAH", OrderDate: 123456,
		Products: []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}}}

	html, err := wayforpay.Purchase(newApp(t, fullEnv).Context(), tx, wayforpay.URLs{})

	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<!DOCTYPE html>",
		`<form id="wayforpay_form"`,
		`action="https://secure.wayforpay.com/pay"`,
		`method="POST"`,
		`name="merchantAccount" value="test_merch_n1"`,
		`name="amount" value="100"`,
		`name="currency" value="UAH"`,
		`name="merchantSignature"`,
		`document.getElementById('wayforpay_form').submit()`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("html lacks %s", want)
		}
	}
}

func TestPurchaseFormDataReturnsCorrectFormData(t *testing.T) {
	tx := wayforpay.Transaction{OrderReference: "ORD1", Amount: 100, Currency: "UAH", OrderDate: 123456,
		Products: []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}}}
	urls := wayforpay.URLs{Return: "http://example.com/return", Service: "http://example.com/service"}

	form, err := wayforpay.PurchaseFormData(newApp(t, fullEnv).Context(), tx, urls)

	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"merchantAccount":    "test_merch_n1",
		"merchantDomainName": "www.market.ua",
		"amount":             100.0,
		"currency":           "UAH",
		"returnUrl":          urls.Return,
		"serviceUrl":         urls.Service,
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
