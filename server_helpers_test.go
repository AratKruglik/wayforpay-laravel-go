package wayforpay_test

import (
	"errors"
	"maps"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

const (
	apiPattern     = "api.wayforpay.com/api"
	regularPattern = "api.wayforpay.com/regularApi"
	mmsPattern     = "api.wayforpay.com/mms/*"
)

const (
	tokenValue = "550e8400-e29b-41d4-a716-446655440000"

	holdTimeoutNotAllowed = "HoldTimeout is only supported for hold (AUTH) operations. Use Hold, HoldFormData or HoldCharge." +
		" For token-based holds use HoldChargeWithToken."
)

// serverEnv is fullEnv without a default hold timeout, plus overrides.
func serverEnv(overrides map[string]string) map[string]string {
	env := maps.Clone(fullEnv)
	delete(env, "WAYFORPAY_HOLD_TIMEOUT")
	maps.Copy(env, overrides)
	return env
}

func fakeServer(t *testing.T, overrides map[string]string, pattern string, answer httpclienttest.Answer) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := newApp(t, serverEnv(overrides))
	return client, httpclienttest.New(client).Respond(pattern, answer).PreventStrayRequests()
}

// sentBody decodes a request body. A whole float is sent as an integer
// (100.0 encodes as 100), so compare amounts and prices with number and numberList.
func sentBody(r *httpclienttest.Request) any {
	body, _ := wire.JSONDecode(r.Body)
	return body
}

func hasKey(body any, key string) bool {
	a, ok := body.(*wire.Array)
	if !ok {
		return false
	}
	_, ok = a.Get(key)
	return ok
}

func numberList(v any) []float64 {
	list, _ := v.([]any)
	out := make([]float64, len(list))
	for i, item := range list {
		switch n := item.(type) {
		case int64:
			out[i] = float64(n)
		case float64:
			out[i] = n
		}
	}
	return out
}

func isSet(body any, key string) bool { return at(body, key) != nil }

func assertAPIError(t testing.TB, err error, message string) *wayforpay.APIError {
	t.Helper()
	var apiErr *wayforpay.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %v (%T), want *APIError %q", err, err, message)
	}
	if apiErr.Message != message {
		t.Fatalf("message = %q, want %q", apiErr.Message, message)
	}
	return apiErr
}

func approvedResponse() httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"transactionStatus": "Approved", "reasonCode": 1100})
}

func waitingAuthResponse() httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"transactionStatus": "WaitingAuthComplete", "reasonCode": 5105})
}

func okMMSResponse() httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"reasonCode": 1100})
}
