package wayforpay_test

import (
	"testing"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestPurchaseWithFullOptionsGeneratesCorrectFormData(t *testing.T) {
	tx := wayforpay.Transaction{
		OrderReference: "FULL_ORD",
		Amount:         500,
		Currency:       "UAH",
		OrderDate:      1234567890,
		Client:         &wayforpay.Client{FirstName: "John", Email: "john@doe.com"},
		PaymentSystems: "card;googlePay",
		RegularMode:    "monthly",
		RegularAmount:  500,
		Products:       []wayforpay.Product{{Name: "Sub", Price: 500, Count: 1}},
	}

	form, err := wayforpay.PurchaseFormData(newApp(t, fullEnv).Context(), tx, wayforpay.URLs{})

	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"merchantAccount": "test_merch_n1",
		"paymentSystems":  "card;googlePay",
		"regularMode":     "monthly",
		"clientFirstName": "John",
		"regularAmount":   500.0,
		"amount":          500.0,
		"currency":        "UAH",
	}
	for name, value := range want {
		if got, _ := formField(form, name); got != value {
			t.Errorf("%s = %#v, want %#v", name, got, value)
		}
	}
}
