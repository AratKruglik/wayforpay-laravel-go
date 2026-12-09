package wayforpay

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

func field(a any, key string) any {
	v, _ := a.(*wire.Array).Get(key)
	return v
}

// The parse_response_* fixtures all exercise returnKey, which no Go operation needs,
// so the check_status and merchant_balance fixtures pin parseResponse instead.
func TestParseResponseMatchFixtures(t *testing.T) {
	cases := map[string]string{
		"check_status_minimal":                           "API",
		"check_status_without_reason_code":               "API",
		"check_status_unknown_reason_code":               "API",
		"check_status_reason_code_string_ok":             "API",
		"check_status_error_declined_with_reason":        "API",
		"check_status_error_declined_without_reason":     "API",
		"check_status_error_declined_reason_code_string": "API",
		"check_status_error_http_404_json":               "API",
		"check_status_error_http_500":                    "API",
		"check_status_error_non_json_body":               "API",
		"hold_charge_pending_reason_code":                "API",
		"merchant_balance_error_declined_without_reason": "MMS API",
		"merchant_balance_error_http_500":                "MMS API",
		"merchant_balance_error_non_json_body":           "MMS API",
	}
	for name, prefix := range cases {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile("testdata/fixtures/requests/" + name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			fixture, _ := wire.JSONDecode(raw)
			fake := field(fixture, "fake_response")
			res := &httpclient.Response{
				Status: int(field(fake, "status").(int64)),
				Body:   []byte(field(fake, "body").(string)),
			}

			got, err := parseResponse(res, prefix)

			expected := field(fixture, "error")
			if expected == nil {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				if want := plain(field(fixture, "result")); !reflect.DeepEqual(got, want) {
					t.Fatalf("result = %#v, want %#v", got, want)
				}
				return
			}
			if got != nil {
				t.Fatalf("result = %#v alongside an error", got)
			}
			if field(expected, "class") == "UnexpectedResponseError" {
				var unexpected *UnexpectedResponseError
				if !errors.As(err, &unexpected) || unexpected.Message != prefix+" response is not a JSON object" {
					t.Fatalf("err = %#v", err)
				}
				return
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %#v, want *APIError", err)
			}
			if apiErr.Message != field(expected, "message") {
				t.Errorf("message = %q, want %q", apiErr.Message, field(expected, "message"))
			}
			wantReason, _ := field(expected, "reason_code").(int64)
			if int64(apiErr.Reason) != wantReason {
				t.Errorf("reason = %d, want %d", apiErr.Reason, wantReason)
			}
			if want := plain(field(expected, "response_data")); !reflect.DeepEqual(apiErr.Response, want) {
				t.Errorf("response = %#v, want %#v", apiErr.Response, want)
			}
		})
	}
}

func TestParseResponseRejectsJSONThatIsNotAnObject(t *testing.T) {
	for _, body := range []string{`[1,2]`, `"text"`, `5`, `null`} {
		_, err := parseResponse(&httpclient.Response{Status: 200, Body: []byte(body)}, "API")
		var unexpected *UnexpectedResponseError
		if !errors.As(err, &unexpected) {
			t.Errorf("body %s: err = %v", body, err)
		}
	}
}

func TestParseResponseUsesTheDescriptionWhenReasonIsNotAString(t *testing.T) {
	_, err := parseResponse(&httpclient.Response{Status: 200, Body: []byte(`{"reasonCode":1101,"reason":42}`)}, "API")
	if err == nil || !strings.Contains(err.Error(), ReasonCode(1101).Description()) {
		t.Fatalf("err = %v", err)
	}
}

func TestPostSendsTheExactJSONBytes(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{New()}},
		laraveltest.Env(map[string]string{"WAYFORPAY_SECRET_KEY": "k"}))
	fake := httpclienttest.New(client).Respond("api.wayforpay.com/*", httpclienttest.Text(`{"reasonCode":1100,"amount":1.5}`))
	body := &wire.Array{}
	body.Set("orderReference", "Київ/1")
	body.Set("amount", 100.0)

	got, err := from(client.Context()).post(client.Context(), "https://api.wayforpay.com/api", "API", body)

	if err != nil || !reflect.DeepEqual(got, map[string]any{"reasonCode": int64(1100), "amount": 1.5}) {
		t.Fatalf("post = %#v, %v", got, err)
	}
	sent := fake.Sent()
	if len(sent) != 1 || sent[0].Method != "POST" || sent[0].Header.Get("Content-Type") != "application/json" {
		t.Fatalf("sent %#v", sent)
	}
	if want := `{"orderReference":"\u041a\u0438\u0457\u0432\/1","amount":100}`; string(sent[0].Body) != want {
		t.Fatalf("body = %s, want %s", sent[0].Body, want)
	}
}

func TestPostWrapsTransportFailures(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{New()}})
	httpclienttest.New(client).Respond("*", httpclienttest.FailedConnection())

	_, err := from(client.Context()).post(client.Context(), "https://api.wayforpay.com/api", "API", &wire.Array{})

	var connErr *httpclient.ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("err = %v, want a wrapped *httpclient.ConnectionError", err)
	}
}
