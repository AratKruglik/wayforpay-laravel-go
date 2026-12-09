package wayforpay

import (
	"cmp"
	"context"
	"strings"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

const (
	payFormURL      = "https://secure.wayforpay.com/pay"
	verifyFormURL   = "https://secure.wayforpay.com/verify"
	purchaseTimeout = 49000
)

// URLs are where WayForPay sends the client (Return) and the payment
// notification (Service). An empty URL is not sent.
type URLs struct {
	Return  string
	Service string
}

// FormField is one field of a payment form. Value is a string, int64, float64
// or, for product lists, []any of those.
type FormField struct {
	Name  string
	Value any
}

// Form is a payment form's fields in the order WayForPay receives them.
type Form []FormField

// MarshalJSON encodes f as a JSON object in field order, escaping "/" and non-ASCII as WayForPay's form endpoint receives them.
func (f Form) MarshalJSON() ([]byte, error) {
	return wire.JSONEncode(f.array()), nil
}

func (f Form) array() *wire.Array {
	a := &wire.Array{}
	for _, field := range f {
		a.Set(field.Name, field.Value)
	}
	return a
}

// Purchase returns an HTML page that posts the payment form to WayForPay.
func Purchase(ctx context.Context, tx Transaction, urls URLs) (string, error) {
	return rendered(PurchaseFormData(ctx, tx, urls))
}

// PurchaseFormData returns the payment form's fields. A Return or Service URL
// of "" or "0" is not sent.
func PurchaseFormData(ctx context.Context, tx Transaction, urls URLs) (Form, error) {
	data, err := from(ctx).purchaseFields(tx, urls, false)
	if err != nil {
		return nil, err
	}
	return formOf(data), nil
}

// Hold returns an HTML page that posts a hold (AUTH) form to WayForPay.
func Hold(ctx context.Context, tx Transaction, urls URLs) (string, error) {
	return rendered(HoldFormData(ctx, tx, urls))
}

// HoldFormData returns the hold form's fields.
func HoldFormData(ctx context.Context, tx Transaction, urls URLs) (Form, error) {
	data, err := from(ctx).purchaseFields(tx, urls, true)
	if err != nil {
		return nil, err
	}
	data.Set("merchantTransactionType", "AUTH")
	return formOf(data), nil
}

func (p *Package) purchaseFields(tx Transaction, urls URLs, hold bool) (*wire.Array, error) {
	if err := tx.Validate(); err != nil {
		return nil, err
	}
	data, err := p.transactionFields(tx, hold)
	if err != nil {
		return nil, err
	}
	data.Merge(arrayOf(
		"merchantAuthType", "SimpleSignature",
		"merchantSignature", p.signer().forPurchase(data),
		"orderTimeout", cmp.Or(tx.OrderTimeout, purchaseTimeout),
		"defaultPaymentSystem", cmp.Or(tx.DefaultPaymentSystem, "card"),
	))
	if tx.Client != nil {
		data.Merge(tx.Client.fields())
	}
	if truthy(urls.Return) {
		if err := validateRedirectURL(urls.Return, "returnUrl"); err != nil {
			return nil, err
		}
		data.Set("returnUrl", urls.Return)
	}
	if truthy(urls.Service) {
		if err := validateRedirectURL(urls.Service, "serviceUrl"); err != nil {
			return nil, err
		}
		data.Set("serviceUrl", urls.Service)
	}
	return data, nil
}

// Verify returns an HTML page that posts a card verification form to
// WayForPay. currency defaults to UAH; urls.Return is required.
func Verify(ctx context.Context, orderReference string, urls URLs, currency string) (string, error) {
	form, err := VerifyFormData(ctx, orderReference, urls, currency)
	if err != nil {
		return "", err
	}
	return renderForm(form, verifyFormURL), nil
}

// VerifyFormData returns the card verification form's fields.
func VerifyFormData(ctx context.Context, orderReference string, urls URLs, currency string) (Form, error) {
	p := from(ctx)
	if currency == "" {
		currency = "UAH"
	}
	if err := validateOrderReference(orderReference); err != nil {
		return nil, err
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}
	if err := validateRedirectURL(urls.Return, "returnUrl"); err != nil {
		return nil, err
	}
	data := arrayOf(
		"merchantAccount", p.cfg.MerchantAccount,
		"merchantDomainName", p.cfg.MerchantDomain,
		"apiVersion", 1,
		"orderReference", orderReference,
		"amount", 0,
		"currency", currency,
		"paymentSystem", "lookupCard",
		"returnUrl", urls.Return,
	)
	if urls.Service != "" {
		if err := validateRedirectURL(urls.Service, "serviceUrl"); err != nil {
			return nil, err
		}
		data.Set("serviceUrl", urls.Service)
	}
	data.Set("merchantSignature", p.signer().forVerify(data))
	return formOf(data), nil
}

func validateRedirectURL(url, field string) error {
	scheme, _ := wire.URLScheme(url)
	if !wire.ValidateURL(url) || (scheme != "http" && scheme != "https") {
		return argumentf("Invalid %s: must be a valid HTTP/HTTPS URL", field)
	}
	return nil
}

func formOf(data *wire.Array) Form {
	form := make(Form, 0, data.Len())
	for _, key := range data.Keys() {
		value, _ := data.Get(key)
		form = append(form, FormField{Name: key, Value: formValue(value)})
	}
	return form
}

func formValue(v any) any {
	switch v := v.(type) {
	case int:
		return int64(v)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = formValue(item)
		}
		return out
	default:
		return v
	}
}

func rendered(form Form, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return renderForm(form, payFormURL), nil
}

// renderForm returns a page that posts form to action as soon as it loads.
func renderForm(form Form, action string) string {
	var inputs strings.Builder
	input := func(name string, value any) {
		inputs.WriteString(`<input type="hidden" name="` + name + `" value="` + wire.EscapeHTML(wire.String(value)) + "\" />\n")
	}
	for _, field := range form {
		if items, ok := field.Value.([]any); ok {
			for _, item := range items {
				input(field.Name+"[]", item)
			}
			continue
		}
		input(field.Name, field.Value)
	}
	return `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <title>Redirecting to payment...</title>
</head>
<body>
    <form id="wayforpay_form" method="POST" action="` + action + `" accept-charset="utf-8">
        ` + inputs.String() + `
    </form>
    <script type="text/javascript">
        document.getElementById('wayforpay_form').submit();
    </script>
</body>
</html>`
}
