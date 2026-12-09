package wayforpay_test

import (
	"errors"
	"fmt"
	"testing"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestAPIErrorUnwrapsItsCause(t *testing.T) {
	cause := &wayforpay.ArgumentError{Message: "Currency is required"}
	err := fmt.Errorf("x: %w", &wayforpay.APIError{Message: "Malformed currency rates response", Err: cause})

	var arg *wayforpay.ArgumentError
	if !errors.As(err, &arg) || arg != cause {
		t.Fatalf("errors.As = %v", arg)
	}
	var api *wayforpay.APIError
	if !errors.As(err, &api) || api.Error() != "Malformed currency rates response" {
		t.Fatalf("APIError = %v", api)
	}
}

func TestErrorsReturnTheirMessageVerbatim(t *testing.T) {
	cases := map[string]error{
		"Amount must be greater than 0":        &wayforpay.ArgumentError{Message: "Amount must be greater than 0"},
		"Refund response is not a JSON object": &wayforpay.UnexpectedResponseError{Message: "Refund response is not a JSON object"},
		"Invalid webhook signature":            wayforpay.ErrSignatureMismatch,
	}
	for want, err := range cases {
		if err.Error() != want {
			t.Errorf("Error() = %q, want %q", err.Error(), want)
		}
	}
}
