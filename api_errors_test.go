package wayforpay_test

import (
	"errors"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

var errorEnv = map[string]string{"WAYFORPAY_SECRET_KEY": "secret"}

func TestServiceReturnsErrorOnAPIFailureForAPIMethods(t *testing.T) {
	client, _ := fakeServer(t, errorEnv, "*", httpclienttest.Text("Server Error").WithStatus(500))

	_, err := wayforpay.CheckStatus(client.Context(), "ORDER123")

	assertAPIError(t, err, "API request failed")
}

func TestServiceReturnsErrorOnBusinessErrorCodeForAPIMethods(t *testing.T) {
	client, _ := fakeServer(t, errorEnv, "*", httpclienttest.JSON(map[string]any{
		"reasonCode": 1101,
		"reason":     "Declined by Bank",
	}))

	_, err := wayforpay.CheckStatus(client.Context(), "ORDER123")

	apiErr := assertAPIError(t, err, "Declined by Bank")
	if apiErr.Reason != wayforpay.ReasonDeclinedByIssuer {
		t.Fatalf("reason = %v, want %v", apiErr.Reason, wayforpay.ReasonDeclinedByIssuer)
	}
}

func TestWebhookReturnsErrorOnInvalidSignature(t *testing.T) {
	data := map[string]any{
		"merchantAccount":   "test",
		"orderReference":    "123",
		"transactionStatus": "Approved",
		"merchantSignature": "invalid_hash",
	}

	_, err := wayforpay.HandleWebhook(newApp(t, serverEnv(errorEnv)).Context(), data)

	if !errors.Is(err, wayforpay.ErrSignatureMismatch) || err.Error() != "Invalid webhook signature" {
		t.Fatalf("err = %v, want ErrSignatureMismatch", err)
	}
}
