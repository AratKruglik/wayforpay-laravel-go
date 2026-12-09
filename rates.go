package wayforpay

import (
	"context"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"

	"go.laravel.com/httpclient"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

var currencyCodePattern = regexp.MustCompile(`^[A-Za-z]{3}\z`)

// CurrencyRates returns WayForPay's rates on orderDate, a Unix timestamp. A
// non-empty currency, in any letter case, narrows the result to that currency.
func CurrencyRates(ctx context.Context, orderDate int64, currency string) (Rates, error) {
	p := from(ctx)
	if orderDate <= 0 {
		return Rates{}, argumentf("orderDate must be a positive unix timestamp")
	}
	if currency != "" && !currencyCodePattern.MatchString(currency) {
		return Rates{}, argumentf("Currency must be a 3-letter code")
	}
	currency = asciiUpper(currency)

	data := arrayOf(
		"transactionType", "CURRENCY_RATES",
		"merchantAccount", p.cfg.MerchantAccount,
		"apiVersion", 1,
		"orderDate", orderDate,
	)
	if currency != "" {
		data.Set("currency", currency)
	}
	data.Set("merchantSignature", p.signer().forCurrencyRates(data))

	res, err := p.send(ctx, apiURL, "API", data)
	if err != nil {
		return Rates{}, err
	}
	json, err := parseRatesResponse(res)
	if err != nil {
		return Rates{}, err
	}
	return buildRates(json, currency)
}

func parseRatesResponse(res *httpclient.Response) (*wire.Array, error) {
	if err := failed(res, "API"); err != nil {
		return nil, err
	}
	decoded, _ := wire.JSONDecode(res.Body)
	json, ok := decoded.(*wire.Array)
	if !ok {
		return nil, &APIError{
			Message:  "Malformed currency rates response",
			Response: map[string]any{"status": int64(res.Status), "body": string(res.Body)},
		}
	}

	rawCode := coalesce(json, "REASONCODE", "reasonCode")
	if rawCode != nil && wire.Int(rawCode) == int64(ReasonOK) {
		return json, nil
	}
	message := "Currency rates request failed"
	if reason, ok := coalesce(json, "REASON", "reason").(string); ok && reason != "" {
		message = reason
	}
	var code ReasonCode
	if rawCode != nil {
		code, _ = ParseReasonCode(wire.Int(rawCode))
	}
	return nil, &APIError{Message: message, Reason: code, Response: plain(json).(map[string]any)}
}

func buildRates(json *wire.Array, currency string) (Rates, error) {
	response := plain(json).(map[string]any)
	rawDate, _ := json.Get("RATESDATE")
	if !wire.IsNumeric(rawDate) || wire.Int(rawDate) <= 0 {
		return Rates{}, &APIError{Message: "Missing or invalid RATESDATE in currency rates response", Reason: ReasonOK, Response: response}
	}

	rawRates, _ := json.Get("RATES")
	rates, ok := normalizeRates(rawRates)
	if !ok {
		return Rates{}, &APIError{Message: "Invalid RATES in currency rates response", Response: response}
	}
	if currency != "" {
		rate, found := rates[currency]
		rates = map[string]float64{}
		if found {
			rates[currency] = rate
		}
	}

	result := Rates{Date: wire.Int(rawDate), ByCurrency: rates}
	if err := result.Validate(); err != nil {
		return Rates{}, &APIError{Message: "Malformed currency rates response", Response: response, Err: err}
	}
	return result, nil
}

// normalizeRates upper-cases the currency codes and accepts only JSON numbers as rates.
func normalizeRates(raw any) (map[string]float64, bool) {
	rates := map[string]float64{}
	add := func(code string, rate any) bool {
		switch rate := rate.(type) {
		case int64:
			rates[asciiUpper(code)] = float64(rate)
		case float64:
			rates[asciiUpper(code)] = rate
		default:
			return false
		}
		return true
	}
	switch raw := raw.(type) {
	case nil:
		return rates, true
	case *wire.Array:
		for _, code := range raw.Keys() {
			rate, _ := raw.Get(code)
			if !add(code, rate) {
				return nil, false
			}
		}
		return rates, true
	case []any:
		for i, rate := range raw {
			if !add(strconv.Itoa(i), rate) {
				return nil, false
			}
		}
		return rates, true
	default:
		return nil, false
	}
}

// coalesce returns the value of the first key present and not null.
func coalesce(a *wire.Array, keys ...string) any {
	for _, key := range keys {
		if v, _ := a.Get(key); v != nil {
			return v
		}
	}
	return nil
}

// Rates are WayForPay's currency rates on a date.
type Rates struct {
	// Date is a Unix timestamp.
	Date       int64
	ByCurrency map[string]float64
}

// Validate reports the first invalid field.
func (r Rates) Validate() error {
	if r.Date <= 0 {
		return argumentf("Rates date must be a positive unix timestamp")
	}
	for _, currency := range slices.Sorted(maps.Keys(r.ByCurrency)) {
		if !currencyKeyPattern.MatchString(currency) {
			return argumentf("Currency rate key must be a 3-letter uppercase code")
		}
		if rate := r.ByCurrency[currency]; math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 {
			return argumentf("Currency rate value must be a finite non-negative float")
		}
	}
	return nil
}
