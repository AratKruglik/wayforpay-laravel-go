package wayforpay

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	laravel "go.laravel.com"
)

// Package installs WayForPay in a Laravel for Go application:
//
//	laravel.Options{Packages: []laravel.Package{wayforpay.New()}}
type Package struct {
	configure []func(cfg *Config)
	cfg       Config
}

// New returns the package. Each configure function runs after the WAYFORPAY_*
// environment variables are read and may change any setting.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: configure}
}

// Register reads the configuration, registers p as the application's
// WayForPay service and adds [CaptureClientIP] to the web and API middleware.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		MerchantAccount:    env.String("WAYFORPAY_MERCHANT_ACCOUNT", ""),
		SecretKey:          env.String("WAYFORPAY_SECRET_KEY", ""),
		MerchantDomain:     env.String("WAYFORPAY_MERCHANT_DOMAIN", ""),
		Timeout:            time.Duration(env.Value("WAYFORPAY_TIMEOUT", 30, parsePositiveInt)) * time.Second,
		DefaultHoldTimeout: env.Value("WAYFORPAY_HOLD_TIMEOUT", 0, parsePositiveInt),
	}
	for _, configure := range p.configure {
		configure(&cfg)
	}
	p.cfg = cfg

	app.Services(p)
	app.Middleware(func(m *laravel.Middleware) {
		m.Web.Append(CaptureClientIP{})
		m.API.Append(CaptureClientIP{})
	})

	return nil
}

func parsePositiveInt(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return 0, errors.New("isn't a positive whole number")
	}
	return n, nil
}

// Config holds the merchant credentials and HTTP settings. fmt and slog show
// SecretKey masked.
type Config struct {
	MerchantAccount string
	SecretKey       string `json:"-"`
	MerchantDomain  string
	// Timeout bounds each WayForPay API call.
	Timeout time.Duration
	// DefaultHoldTimeout applies to holds whose Transaction sets none; zero means not set.
	DefaultHoldTimeout int
}

type maskedConfig Config

func (c Config) masked() maskedConfig {
	if c.SecretKey != "" {
		c.SecretKey = "********"
	}
	return maskedConfig(c)
}

// Format prints c with its secret key masked.
func (c Config) Format(f fmt.State, verb rune) { fmt.Fprintf(f, fmt.FormatString(f, verb), c.masked()) }

// LogValue logs c with its secret key masked.
func (c Config) LogValue() slog.Value { return slog.AnyValue(c.masked()) }

// Format prints p's configuration with its secret key masked.
func (p *Package) Format(f fmt.State, verb rune) { p.cfg.Format(f, verb) }

// LogValue logs p's configuration with its secret key masked.
func (p *Package) LogValue() slog.Value { return p.cfg.LogValue() }

// from returns the WayForPay service installed on ctx's application.
func from(ctx context.Context) *Package {
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Sprintf("%v (add wayforpay.New() to laravel.Options.Packages)", r))
		}
	}()
	return laravel.ServicesOf[*Package](ctx)
}
