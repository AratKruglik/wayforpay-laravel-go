package wayforpay_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/laraveltest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

const (
	exampleMerchantAccount = "test_merch_n1"
	exampleSecretKey       = "flk3409refn54t54t*FNJRET"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// exampleContext builds an application without a testing.TB, which an Example does not have,
// and answers every outgoing HTTP request with reply so that nothing reaches the network.
// In a handler, a job or a listener the context is r.Context() or the ctx it receives.
func exampleContext(reply string) (context.Context, func()) {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Env: config.NewEnv(map[string]string{
			"WAYFORPAY_MERCHANT_ACCOUNT": exampleMerchantAccount,
			"WAYFORPAY_SECRET_KEY":       exampleSecretKey,
			"OTEL_SDK_DISABLED":          "true",
		}),
		Logger:   slog.New(slog.DiscardHandler),
		Packages: []laravel.Package{wayforpay.New()},
		HTTP: func(c *httpclient.Client) *httpclient.Client {
			return c.Transport(roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": {"application/json"}},
					Body:       io.NopCloser(bytes.NewBufferString(reply)),
					Request:    r,
				}, nil
			}))
		},
	})
	if err != nil {
		panic(err)
	}
	return app.Context(context.Background()), func() { _ = app.Close() }
}

// webhookSignature signs the payload fields in the order WayForPay does.
func webhookSignature(fields ...string) string {
	mac := hmac.New(md5.New, []byte(exampleSecretKey))
	mac.Write([]byte(strings.Join(fields, ";")))
	return hex.EncodeToString(mac.Sum(nil))
}

func ExamplePurchase() {
	ctx, done := exampleContext("")
	defer done()

	html, err := wayforpay.Purchase(ctx, wayforpay.Transaction{
		OrderReference: "ORDER_1415379863",
		Amount:         100.50,
		Currency:       "UAH",
		OrderDate:      1415379863,
		Products:       []wayforpay.Product{{Name: "T-Shirt", Price: 100.50, Count: 1}},
		Client:         &wayforpay.Client{FirstName: "John", LastName: "Doe", Email: "john@example.com"},
	}, wayforpay.URLs{
		Return:  "https://myshop.com/payment/success",
		Service: "https://myshop.com/api/wayforpay/callback",
	})

	fmt.Println(err, strings.Contains(html, "https://secure.wayforpay.com/pay"))
	// Output: <nil> true
}

func ExampleRefund() {
	ctx, done := exampleContext(`{"transactionStatus":"Refunded","reasonCode":1100}`)
	defer done()

	res, err := wayforpay.Refund(ctx, "ORDER_123", 50.00, "UAH", "Customer return")

	fmt.Println(res["transactionStatus"], err)
	// Output: Refunded <nil>
}

func ExampleHandleWebhook() {
	ctx, done := exampleContext("")
	defer done()

	payload := map[string]any{
		"merchantAccount":   exampleMerchantAccount,
		"orderReference":    "ORDER_123",
		"amount":            "100.50",
		"currency":          "UAH",
		"authCode":          "123456",
		"cardPan":           "41****1111",
		"transactionStatus": "Approved",
		"reasonCode":        "1100",
	}
	payload["merchantSignature"] = webhookSignature(
		exampleMerchantAccount, "ORDER_123", "100.50", "UAH", "123456", "41****1111", "Approved", "1100",
	)

	ack, err := wayforpay.HandleWebhook(ctx, payload)

	fmt.Println(ack.OrderReference, ack.Status, err)
	// Output: ORDER_123 accept <nil>
}
