package wayforpay_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

const webhookPath = "/api/wayforpay/callback"

func postWebhook(client *laraveltest.Client, f *wire.Array) *webtest.Response {
	return client.PostBody(webhookPath, text(f, "content_type"), []byte(text(f, "raw_body")))
}

func decodedBody(t *testing.T, res *webtest.Response) *wire.Array {
	t.Helper()
	body, ok := wire.JSONDecode([]byte(res.Body))
	a, isObject := body.(*wire.Array)
	if !ok || !isObject {
		t.Fatalf("response is not a JSON object: %s", res.Body)
	}
	return a
}

func fixturePaths(t *testing.T, dir string, want int) []string {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join("testdata/fixtures", dir, "*.json"))
	if len(paths) != want {
		t.Fatalf("%d fixtures in %s, want %d", len(paths), dir, want)
	}
	return paths
}

func TestWebhooksMatchFixtures(t *testing.T) {
	for _, path := range fixturePaths(t, "webhook", 43) {
		t.Run(strings.TrimSuffix(filepath.Base(path), ".json"), func(t *testing.T) {
			f := loadFixture(t, path)
			client := newApp(t, fullEnv)
			client.Freeze()
			dispatched := eventtest.New(client)

			res := postWebhook(client, f)

			res.AssertStatus(int(integer(f, "status")))
			body := decodedBody(t, res)
			if res.Status == 200 {
				time, _ := body.Get("time")
				signature, _ := body.Get("signature")
				if time != client.Now().Unix() {
					t.Errorf("time = %v, want %d", time, client.Now().Unix())
				}
				ref := text(f, "response_without_time", "orderReference")
				if want := wayforpay.ResponseSignature(secret, ref, "accept", client.Now().Unix()); signature != want {
					t.Errorf("signature = %v, want %s", signature, want)
				}
				body = withoutKeys(body, "time", "signature")
			}
			if got, want := wayforpay.Plain(body), wayforpay.Plain(at(f, "response_without_time")); !reflect.DeepEqual(got, want) {
				t.Errorf("response = %#v, want %#v", got, want)
			}
			events := dispatched.Dispatched[wayforpay.CallbackReceived]()
			if at(f, "dispatched") != true {
				dispatched.AssertNothingDispatched()
				return
			}
			if len(events) != 1 {
				t.Fatalf("%d events dispatched, want 1", len(events))
			}
			if want := wayforpay.Plain(at(f, "event_data")); !reflect.DeepEqual(events[0].Data, want) {
				t.Errorf("event data = %#v, want %#v", events[0].Data, want)
			}
		})
	}
}

func withoutKeys(a *wire.Array, keys ...string) *wire.Array {
	out := &wire.Array{}
	for _, key := range a.Keys() {
		if !slices.Contains(keys, key) {
			v, _ := a.Get(key)
			out.Set(key, v)
		}
	}
	return out
}

func listenerError(listener any) error {
	message := text(listener, "message")
	switch text(listener, "class") {
	case "error":
		return errors.New(message)
	case "APIError":
		return &wayforpay.APIError{Message: message}
	case "ErrSignatureMismatch":
		return wayforpay.ErrSignatureMismatch
	}
	return nil
}

func TestWebhookErrorsMatchFixtures(t *testing.T) {
	for _, path := range fixturePaths(t, "webhook_errors", 7) {
		t.Run(strings.TrimSuffix(filepath.Base(path), ".json"), func(t *testing.T) {
			f := loadFixture(t, path)
			calls := 0
			listen := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
				options.Listeners = append(options.Listeners, laravel.Listen(func(_ context.Context, _ wayforpay.CallbackReceived) error {
					calls++
					return listenerError(at(f, "listener"))
				}))
			})
			client := newApp(t, fullEnv, listen)

			res := postWebhook(client, f)

			res.AssertStatus(int(integer(f, "status")))
			if want := at(f, "response"); want != nil {
				if got := wayforpay.Plain(decodedBody(t, res)); !reflect.DeepEqual(got, wayforpay.Plain(want)) {
					t.Errorf("response = %#v, want %#v", got, wayforpay.Plain(want))
				}
			}
			if dispatched := at(f, "dispatched") == true; dispatched != (calls == 1) {
				t.Errorf("listener ran %d times, dispatched = %v", calls, dispatched)
			}
		})
	}
}
