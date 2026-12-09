package wayforpay_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

// update_partner_full.json sends its updates in the caller's key order; Go sends
// them in PartnerUpdate's field order (ADR 0018), so that body is compared decoded.
var comparedDecoded = map[string]bool{"update_partner_full.json": true}

func loadFixture(t testing.TB, path string) *wire.Array {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if decoded, ok := wire.JSONDecode(raw); ok {
		return decoded.(*wire.Array)
	}
	// webhook/json_depth_512.json itself nests deeper than JSONDecode accepts...
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var decoded any
	if err := dec.Decode(&decoded); err != nil {
		t.Fatalf("%s is not JSON: %v", path, err)
	}
	return fixtureShaped(decoded).(*wire.Array)
}

func fixtureShaped(v any) any {
	switch v := v.(type) {
	case map[string]any:
		a := &wire.Array{}
		for key, item := range v {
			a.Set(key, fixtureShaped(item))
		}
		return a
	case []any:
		for i, item := range v {
			v[i] = fixtureShaped(item)
		}
		return v
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
		f, _ := v.Float64()
		return f
	}
	return v
}

func at(v any, keys ...string) any {
	for _, key := range keys {
		a, ok := v.(*wire.Array)
		if !ok {
			return nil
		}
		v, _ = a.Get(key)
	}
	return v
}

func text(v any, keys ...string) string {
	s, _ := at(v, keys...).(string)
	return s
}

func integer(v any, keys ...string) int64 {
	n, _ := at(v, keys...).(int64)
	return n
}

func number(v any, keys ...string) float64 {
	switch n := at(v, keys...).(type) {
	case int64:
		return float64(n)
	case float64:
		return n
	}
	return 0
}

func envFor(cfg any) map[string]string {
	env := map[string]string{
		"WAYFORPAY_MERCHANT_ACCOUNT": text(cfg, "merchant_account"),
		"WAYFORPAY_SECRET_KEY":       text(cfg, "secret_key"),
		"WAYFORPAY_MERCHANT_DOMAIN":  text(cfg, "merchant_domain"),
		"WAYFORPAY_TIMEOUT":          strconv.FormatInt(integer(cfg, "timeout"), 10),
	}
	if hold := integer(cfg, "default_hold_timeout"); hold != 0 {
		env["WAYFORPAY_HOLD_TIMEOUT"] = strconv.FormatInt(hold, 10)
	}
	return env
}

func productsFrom(v any) []wayforpay.Product {
	list, _ := v.([]any)
	products := make([]wayforpay.Product, 0, len(list))
	for _, p := range list {
		products = append(products, wayforpay.Product{Name: text(p, "name"), Price: number(p, "price"), Count: int(integer(p, "count"))})
	}
	return products
}

func transactionFrom(v any) wayforpay.Transaction {
	tx := wayforpay.Transaction{
		OrderReference:       text(v, "orderReference"),
		Amount:               number(v, "amount"),
		Currency:             text(v, "currency"),
		OrderDate:            integer(v, "orderDate"),
		Products:             productsFrom(at(v, "products")),
		PaymentSystems:       text(v, "paymentSystems"),
		DefaultPaymentSystem: text(v, "defaultPaymentSystem"),
		OrderTimeout:         int(integer(v, "orderTimeout")),
		OrderLifetime:        int(integer(v, "orderLifetime")),
		RegularMode:          text(v, "regularMode"),
		RegularOn:            text(v, "regularOn"),
		DateNext:             text(v, "dateNext"),
		DateEnd:              text(v, "dateEnd"),
		RegularCount:         int(integer(v, "regularCount")),
		RegularAmount:        number(v, "regularAmount"),
		HoldTimeout:          int(integer(v, "holdTimeout")),
	}
	if c := at(v, "client"); c != nil {
		tx.Client = &wayforpay.Client{
			FirstName: text(c, "nameFirst"), LastName: text(c, "nameLast"), Email: text(c, "email"),
			Phone: text(c, "phone"), Address: text(c, "address"), City: text(c, "city"), Country: text(c, "country"),
		}
	}
	return tx
}

func cardFrom(v any) wayforpay.Card {
	return wayforpay.Card{Number: text(v, "cardNumber"), ExpMonth: text(v, "expMonth"), ExpYear: text(v, "expYear"), CVV: text(v, "cvv"), Holder: text(v, "holderName")}
}

func compensationFrom(v any) (*wayforpay.CompensationCard, *wayforpay.CompensationAccount) {
	var card *wayforpay.CompensationCard
	if c := at(v, "compensationCard"); c != nil {
		card = &wayforpay.CompensationCard{Number: text(c, "cardNumber"), ExpMonth: text(c, "expMonth"), ExpYear: text(c, "expYear"), CVV: text(c, "cvv"), Holder: text(c, "holderName")}
	}
	var account *wayforpay.CompensationAccount
	if a := at(v, "compensationAccount"); a != nil {
		account = &wayforpay.CompensationAccount{IBAN: text(a, "iban"), OKPO: text(a, "okpo"), Name: text(a, "name"), MFO: text(a, "mfo")}
	}
	return card, account
}

func partnerFrom(v any) wayforpay.Partner {
	card, account := compensationFrom(v)
	return wayforpay.Partner{
		PartnerCode: text(v, "partnerCode"), Site: text(v, "site"), Phone: text(v, "phone"), Email: text(v, "email"),
		Description: text(v, "description"), CompensationCard: card, CompensationAccount: account,
		CompensationCardToken: text(v, "compensationCardToken"),
	}
}

func merchantFrom(v any) wayforpay.Merchant {
	card, account := compensationFrom(v)
	return wayforpay.Merchant{
		Site: text(v, "site"), Phone: text(v, "phone"), Email: text(v, "email"), Description: text(v, "description"),
		CompensationCard: card, CompensationAccount: account, CompensationCardToken: text(v, "compensationCardToken"),
	}
}

func partnerUpdateFrom(v any) wayforpay.PartnerUpdate {
	return wayforpay.PartnerUpdate{
		Site: text(v, "site"), Phone: text(v, "phone"), Email: text(v, "email"), Description: text(v, "description"),
		CompensationCardNumber: text(v, "compensationCardNumber"), CompensationCardExpYear: text(v, "compensationCardExpYear"),
		CompensationCardExpMonth: text(v, "compensationCardExpMonth"), CompensationCardCVV: text(v, "compensationCardCvv"),
		CompensationCardHolder: text(v, "compensationCardHolder"), CompensationCardToken: text(v, "compensationCardToken"),
		CompensationAccount: text(v, "compensationAccount"), CompensationAccountIBAN: text(v, "compensationAccountIban"),
		CompensationAccountMFO: text(v, "compensationAccountMfo"), CompensationAccountOKPO: text(v, "compensationAccountOkpo"),
		CompensationAccountName: text(v, "compensationAccountName"),
	}
}

func transferFrom(v any) wayforpay.AccountTransfer {
	return wayforpay.AccountTransfer{
		OrderReference: text(v, "orderReference"), Amount: number(v, "amount"), Currency: text(v, "currency"),
		IBAN: text(v, "iban"), OKPO: text(v, "okpo"), AccountName: text(v, "accountName"),
		Description: text(v, "description"), ServiceURL: text(v, "serviceUrl"), RecipientLastName: text(v, "recipientLastName"),
		RecipientPhone: text(v, "recipientPhone"), RecipientEmail: text(v, "recipientEmail"),
	}
}

func ratesResult(r wayforpay.Rates, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	rates := map[string]any{}
	for currency, rate := range r.ByCurrency {
		rates[currency] = rate
	}
	return map[string]any{"ratesDate": r.Date, "rates": rates}, nil
}

type callFunc func(ctx context.Context, a any) (any, error)

func result(m map[string]any, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return m, nil
}

var calls = map[string]callFunc{
	"CreateInvoice": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.CreateInvoice(ctx, transactionFrom(at(a, "transaction")), text(a, "serviceUrl")))
	},
	"RemoveInvoice": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.RemoveInvoice(ctx, text(a, "orderReference")))
	},
	"Charge": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.Charge(ctx, transactionFrom(at(a, "transaction")), cardFrom(at(a, "card")), text(a, "serviceUrl")))
	},
	"HoldCharge": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.HoldCharge(ctx, transactionFrom(at(a, "transaction")), cardFrom(at(a, "card")), text(a, "serviceUrl")))
	},
	"ChargeWithToken": func(ctx context.Context, a any) (any, error) {
		token := wayforpay.CardToken{RecToken: text(a, "token", "recToken")}
		return result(wayforpay.ChargeWithToken(ctx, transactionFrom(at(a, "transaction")), token, text(a, "serviceUrl")))
	},
	"HoldChargeWithToken": func(ctx context.Context, a any) (any, error) {
		token := wayforpay.CardToken{RecToken: text(a, "token", "recToken")}
		return result(wayforpay.HoldChargeWithToken(ctx, transactionFrom(at(a, "transaction")), token, text(a, "serviceUrl")))
	},
	"CheckStatus": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.CheckStatus(ctx, text(a, "orderReference")))
	},
	"Refund": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.Refund(ctx, text(a, "orderReference"), number(a, "amount"), text(a, "currency"), text(a, "comment")))
	},
	"CancelHold": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.CancelHold(ctx, text(a, "orderReference"), number(a, "amount"), text(a, "currency"), text(a, "comment")))
	},
	"P2PCredit": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.P2PCredit(ctx, text(a, "orderReference"), number(a, "amount"), text(a, "currency"), text(a, "cardBeneficiary"), text(a, "rec2Token")))
	},
	"Settle": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.Settle(ctx, text(a, "orderReference"), number(a, "amount"), text(a, "currency"), productsFrom(at(a, "products"))))
	},
	"SuspendRecurring": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.SuspendRecurring(ctx, text(a, "orderReference")))
	},
	"ResumeRecurring": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.ResumeRecurring(ctx, text(a, "orderReference")))
	},
	"RemoveRecurring": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.RemoveRecurring(ctx, text(a, "orderReference")))
	},
	"P2PAccount": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.P2PAccount(ctx, transferFrom(at(a, "transfer"))))
	},
	"CurrencyRates": func(ctx context.Context, a any) (any, error) {
		return ratesResult(wayforpay.CurrencyRates(ctx, integer(a, "orderDate"), text(a, "currency")))
	},
	"AddPartner": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.AddPartner(ctx, partnerFrom(at(a, "partner"))))
	},
	"PartnerInfo": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.PartnerInfo(ctx, text(a, "partnerCode")))
	},
	"UpdatePartner": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.UpdatePartner(ctx, text(a, "partnerCode"), partnerUpdateFrom(at(a, "updates"))))
	},
	"AddMerchant": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.AddMerchant(ctx, merchantFrom(at(a, "merchant"))))
	},
	"MerchantInfo": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.MerchantInfo(ctx, text(a, "merchantAccountInfo"), text(a, "secretKey")))
	},
	"MerchantBalance": func(ctx context.Context, a any) (any, error) {
		return result(wayforpay.MerchantBalance(ctx, text(a, "toDate")))
	},
}

func TestRequestsMatchFixtures(t *testing.T) {
	paths, _ := filepath.Glob("testdata/fixtures/requests/*.json")
	checked := 0
	for _, path := range paths {
		name := filepath.Base(path)
		checked++
		t.Run(strings.TrimSuffix(name, ".json"), func(t *testing.T) {
			f := loadFixture(t, path)
			call, ok := calls[text(f, "call")]
			if !ok {
				t.Fatalf("no Go call for %q", text(f, "call"))
			}
			client := newApp(t, envFor(at(f, "config")))
			fake := httpclienttest.New(client).
				Respond("*", httpclienttest.Text(text(f, "fake_response", "body")).WithStatus(int(integer(f, "fake_response", "status")))).
				PreventStrayRequests()

			got, err := call(client.Context(), at(f, "args"))

			assertSent(t, name, fake.Sent(), at(f, "sent"))
			assertOutcome(t, got, err, f)
		})
	}
	if checked != 86 {
		t.Fatalf("checked %d fixtures, want 86", checked)
	}
}

func assertSent(t *testing.T, name string, sent []*httpclienttest.Request, expected any) {
	t.Helper()
	want, _ := expected.([]any)
	if len(sent) != len(want) {
		t.Fatalf("sent %d requests, want %d", len(sent), len(want))
	}
	for i, req := range sent {
		w := want[i]
		if req.Method != text(w, "method") || req.URL != text(w, "url") || req.Header.Get("Content-Type") != text(w, "content_type") {
			t.Errorf("request %d = %s %s (%s), want %s %s (%s)", i, req.Method, req.URL, req.Header.Get("Content-Type"),
				text(w, "method"), text(w, "url"), text(w, "content_type"))
		}
		if comparedDecoded[name] {
			gotBody, _ := wire.JSONDecode(req.Body)
			wantBody, _ := wire.JSONDecode([]byte(text(w, "body")))
			if !reflect.DeepEqual(wayforpay.Plain(gotBody), wayforpay.Plain(wantBody)) {
				t.Errorf("body %d = %s, want %s (decoded)", i, req.Body, text(w, "body"))
			}
			continue
		}
		if string(req.Body) != text(w, "body") {
			t.Errorf("body %d =\n%s\nwant\n%s", i, req.Body, text(w, "body"))
		}
	}
}

func assertOutcome(t *testing.T, got any, err error, f *wire.Array) {
	t.Helper()
	expected := at(f, "error")
	if expected == nil {
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if want := wayforpay.Plain(at(f, "result")); !reflect.DeepEqual(got, want) {
			t.Fatalf("result = %#v\nwant %#v", got, want)
		}
		return
	}
	switch class := text(expected, "class"); class {
	case "APIError":
		var apiErr *wayforpay.APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("err = %#v, want *APIError", err)
		}
		if apiErr.Message != text(expected, "message") || int64(apiErr.Reason) != integer(expected, "reason_code") {
			t.Errorf("err = %q (%d), want %q (%d)", apiErr.Message, apiErr.Reason, text(expected, "message"), integer(expected, "reason_code"))
		}
		if want := wayforpay.Plain(at(expected, "response_data")); !reflect.DeepEqual(apiErr.Response, want) {
			t.Errorf("response = %#v\nwant %#v", apiErr.Response, want)
		}
	case "ArgumentError":
		assertArgumentError(t, err, text(expected, "message"))
	case "UnexpectedResponseError":
		var unexpected *wayforpay.UnexpectedResponseError
		if !errors.As(err, &unexpected) || unexpected.Message != text(expected, "message") {
			t.Fatalf("err = %#v, want *UnexpectedResponseError %q", err, text(expected, "message"))
		}
	default:
		t.Fatalf("unknown error class %s", class)
	}
}
