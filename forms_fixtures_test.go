package wayforpay_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

type formCalls struct {
	html func(ctx context.Context, args any) (string, error)
	data func(ctx context.Context, args any) (wayforpay.Form, error)
}

func urlsFrom(args any) wayforpay.URLs {
	return wayforpay.URLs{Return: text(args, "returnUrl"), Service: text(args, "serviceUrl")}
}

var forms = map[string]formCalls{
	"Purchase": {
		html: func(ctx context.Context, a any) (string, error) {
			return wayforpay.Purchase(ctx, transactionFrom(at(a, "transaction")), urlsFrom(a))
		},
		data: func(ctx context.Context, a any) (wayforpay.Form, error) {
			return wayforpay.PurchaseFormData(ctx, transactionFrom(at(a, "transaction")), urlsFrom(a))
		},
	},
	"Hold": {
		html: func(ctx context.Context, a any) (string, error) {
			return wayforpay.Hold(ctx, transactionFrom(at(a, "transaction")), urlsFrom(a))
		},
		data: func(ctx context.Context, a any) (wayforpay.Form, error) {
			return wayforpay.HoldFormData(ctx, transactionFrom(at(a, "transaction")), urlsFrom(a))
		},
	},
	"Verify": {
		html: func(ctx context.Context, a any) (string, error) {
			return wayforpay.Verify(ctx, text(a, "orderReference"), urlsFrom(a), text(a, "currency"))
		},
		data: func(ctx context.Context, a any) (wayforpay.Form, error) {
			return wayforpay.VerifyFormData(ctx, text(a, "orderReference"), urlsFrom(a), text(a, "currency"))
		},
	},
}

func TestFormsMatchFixtures(t *testing.T) {
	paths, _ := filepath.Glob("testdata/fixtures/forms/*.json")
	checked := 0
	for _, path := range paths {
		name := filepath.Base(path)
		checked++
		t.Run(strings.TrimSuffix(name, ".json"), func(t *testing.T) {
			f := loadFixture(t, path)
			call, ok := forms[text(f, "call")]
			if !ok {
				t.Fatalf("no Go call for %q", text(f, "call"))
			}
			client := newApp(t, envFor(at(f, "config")))
			httpclienttest.New(client).PreventStrayRequests()
			ctx, args := client.Context(), at(f, "args")

			html, htmlErr := call.html(ctx, args)
			form, dataErr := call.data(ctx, args)

			if at(f, "error") != nil {
				assertOutcome(t, nil, htmlErr, f)
				assertOutcome(t, nil, dataErr, f)
				return
			}
			if htmlErr != nil || dataErr != nil {
				t.Fatalf("errors: %v, %v", htmlErr, dataErr)
			}
			if html != text(f, "html") {
				t.Errorf("html =\n%s\nwant\n%s", html, text(f, "html"))
			}
			got, err := form.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			if want := string(wire.JSONEncode(at(f, "form_data"))); string(got) != want {
				t.Errorf("form data =\n%s\nwant\n%s", got, want)
			}
		})
	}
	if checked != 20 {
		t.Fatalf("checked %d fixtures, want 20", checked)
	}
}
