package wayforpay_test

import (
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func assertArgumentError(t *testing.T, err error, message string) {
	t.Helper()
	var arg *wayforpay.ArgumentError
	if !errors.As(err, &arg) {
		t.Fatalf("got %v (%T), want ArgumentError %q", err, err, message)
	}
	if arg.Message != message {
		t.Fatalf("message = %q, want %q", arg.Message, message)
	}
}

func assertValid(t *testing.T, v interface{ Validate() error }) {
	t.Helper()
	if err := v.Validate(); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
}

func newApp(t testing.TB, env map[string]string, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{wayforpay.New()},
		Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
			route.Handle("POST /wayforpay/callback", wayforpay.Webhook)
		}},
	}, append([]laraveltest.Option{laraveltest.Env(env)}, with...)...)
}
