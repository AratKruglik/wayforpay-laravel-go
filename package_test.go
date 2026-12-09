package wayforpay_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

const secret = "flk3409refn54t54t*FNJRET"

var fullEnv = map[string]string{
	"WAYFORPAY_MERCHANT_ACCOUNT": "test_merch_n1",
	"WAYFORPAY_SECRET_KEY":       secret,
	"WAYFORPAY_MERCHANT_DOMAIN":  "www.market.ua",
	"WAYFORPAY_TIMEOUT":          "12",
	"WAYFORPAY_HOLD_TIMEOUT":     "3600",
}

func TestConfigIsReadFromTheEnvironment(t *testing.T) {
	got := wayforpay.ConfigOf(newApp(t, fullEnv).Context())
	want := wayforpay.Config{
		MerchantAccount:    "test_merch_n1",
		SecretKey:          secret,
		MerchantDomain:     "www.market.ua",
		Timeout:            12 * time.Second,
		DefaultHoldTimeout: 3600,
	}
	if got != want {
		t.Fatalf("config = %#v, want %#v", got, want)
	}

	defaults := wayforpay.ConfigOf(newApp(t, map[string]string{"WAYFORPAY_SECRET_KEY": secret}).Context())
	if defaults.Timeout != 30*time.Second || defaults.DefaultHoldTimeout != 0 || defaults.MerchantDomain != "" {
		t.Fatalf("defaults = %#v", defaults)
	}
}

func startupError(env map[string]string) error {
	app, err := laravel.New(laravel.Options{
		Env:      config.NewEnv(env),
		Packages: []laravel.Package{wayforpay.New()},
	})
	if err == nil {
		_ = app.Close()
	}
	return err
}

func TestInvalidTimeoutStopsTheApplication(t *testing.T) {
	for _, value := range []string{"abc", "5.5", "0", "-5"} {
		err := startupError(map[string]string{"WAYFORPAY_TIMEOUT": value})
		if err == nil || !strings.Contains(err.Error(), "WAYFORPAY_TIMEOUT") {
			t.Errorf("WAYFORPAY_TIMEOUT=%q: err = %v", value, err)
		}
	}
}

func TestNonPositiveHoldTimeoutStopsTheApplication(t *testing.T) {
	for _, value := range []string{"0", "-5", "abc"} {
		err := startupError(map[string]string{"WAYFORPAY_HOLD_TIMEOUT": value})
		if err == nil || !strings.Contains(err.Error(), "isn't a positive whole number") {
			t.Errorf("WAYFORPAY_HOLD_TIMEOUT=%q: err = %v", value, err)
		}
	}
}

func TestConfigureFunctionsOverrideTheEnvironment(t *testing.T) {
	pkg := wayforpay.New(func(cfg *wayforpay.Config) {
		cfg.MerchantAccount = "override"
		cfg.Timeout = time.Second
	})
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}}, laraveltest.Env(fullEnv))

	got := wayforpay.ConfigOf(client.Context())
	if got.MerchantAccount != "override" || got.Timeout != time.Second || got.SecretKey != secret {
		t.Fatalf("config = %#v", got)
	}
}

func TestRegisterIsRepeatable(t *testing.T) {
	pkg := wayforpay.New()
	var stacks [][]string
	options := laravel.Options{
		Packages: []laravel.Package{pkg},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			stacks = append(stacks, m.Web.Names(), m.API.Names())
		},
	}

	first := wayforpay.ConfigOf(laraveltest.New(t, options, laraveltest.Env(fullEnv)).Context())
	second := wayforpay.ConfigOf(laraveltest.New(t, options, laraveltest.Env(fullEnv)).Context())

	if first != second {
		t.Fatalf("configs differ: %#v and %#v", first, second)
	}
	if len(stacks) != 4 {
		t.Fatalf("saw %d middleware stacks, want 4", len(stacks))
	}
	const capture = "github.com/AratKruglik/wayforpay-laravel-go.CaptureClientIP"
	for _, names := range stacks {
		if n := countOf(names, capture); n != 1 {
			t.Fatalf("stack %v has %d CaptureClientIP, want 1", names, n)
		}
	}
}

func countOf(names []string, name string) int {
	n := 0
	for _, s := range names {
		if s == name {
			n++
		}
	}
	return n
}

func TestCallWithoutThePackagePanicsWithAHint(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "wayforpay.New()") {
			t.Fatalf("recovered %v, want a hint naming wayforpay.New()", r)
		}
	}()
	wayforpay.ConfigOf(context.Background())
}

func TestConfigMasksTheSecretKey(t *testing.T) {
	cfg := wayforpay.ConfigOf(newApp(t, fullEnv).Context())
	var out []string
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		out = append(out, fmt.Sprintf(verb, cfg))
	}
	var logs bytes.Buffer
	slog.New(slog.NewTextHandler(&logs, nil)).Info("cfg", "cfg", cfg)
	slog.New(slog.NewJSONHandler(&logs, nil)).Info("cfg", "cfg", cfg)
	out = append(out, logs.String())

	for _, s := range out {
		if strings.Contains(s, secret) || strings.Contains(s, "FNJRET") {
			t.Errorf("%q leaks the secret key", s)
		}
		if !strings.Contains(s, "test_merch_n1") {
			t.Errorf("%q lacks the merchant account", s)
		}
	}
}

func TestPackageDoesNotLeakTheSecretKey(t *testing.T) {
	pkg := laravel.ServicesOf[*wayforpay.Package](newApp(t, fullEnv).Context())
	for _, s := range renderings(t, pkg) {
		if strings.Contains(s, "FNJRET") {
			t.Errorf("%q leaks the secret key", s)
		}
	}
}

func TestClientIPIsCapturedOnWebAndAPIRoutes(t *testing.T) {
	ip := func(r *web.Request) *web.Response { return web.Text(wayforpay.ClientIP(r)) }
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{wayforpay.New()},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) { route.Get("/ip", ip) },
			API: func(route *routing.Router, _ *config.Config) { route.Get("/ip", ip) },
		},
	}, laraveltest.Env(fullEnv))

	for _, path := range []string{"/ip", "/api/ip"} {
		client.WithIP("203.0.113.7").Get(path).AssertOK().AssertSee("203.0.113.7")
	}
	if got := wayforpay.ClientIP(client.Context()); got != "127.0.0.1" {
		t.Fatalf("clientIP outside a request = %q, want 127.0.0.1", got)
	}
}
