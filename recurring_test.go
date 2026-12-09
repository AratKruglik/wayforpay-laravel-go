package wayforpay_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestRegularAPIMethodsSendCorrectRequest(t *testing.T) {
	client, _ := fakeServer(t, nil, regularPattern, httpclienttest.JSON(map[string]any{
		"reason":     "Ok",
		"reasonCode": 1100,
	}))

	suspended, err := wayforpay.SuspendRecurring(client.Context(), "ORD_REG")
	if err != nil {
		t.Fatal(err)
	}
	if suspended["reason"] != "Ok" {
		t.Fatalf("suspend response = %#v", suspended)
	}

	resumed, err := wayforpay.ResumeRecurring(client.Context(), "ORD_REG")
	if err != nil {
		t.Fatal(err)
	}
	if resumed["reason"] != "Ok" {
		t.Fatalf("resume response = %#v", resumed)
	}
}
