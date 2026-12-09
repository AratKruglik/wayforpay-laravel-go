package wayforpay_test

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"reflect"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

const ratesOrderDate = 1519885604

func fakeCurrencyRatesResponse() map[string]any {
	return map[string]any{
		"REASONCODE": 1100,
		"REASON":     "OK",
		"RATESDATE":  1519115604,
		"RATES": map[string]any{
			"AUD": 19.41, "BTC": 192278, "CAD": 19.44, "CHF": 27.08, "CNY": 3.85,
			"CZK": 1.11, "EUR": 29.76, "GBP": 33.78, "HKD": 3.37, "ILS": 7.39,
			"JPY": 0.23, "KZT": 0.08, "PLN": 7.04, "SGD": 18.98, "USD": 26.45,
		},
	}
}

func ratesResponseWith(overrides map[string]any) map[string]any {
	response := map[string]any{"REASONCODE": 1100, "REASON": "OK", "RATESDATE": 1519115604}
	for key, value := range overrides {
		response[key] = value
	}
	return response
}

func fakeRates(t *testing.T, response any) (context.Context, *httpclienttest.Fake) {
	t.Helper()
	client, fake := fakeServer(t, nil, apiPattern, httpclienttest.JSON(response))
	return client.Context(), fake
}

func ratesSignature(secret string, orderDate string) string {
	mac := hmac.New(md5.New, []byte(secret))
	mac.Write([]byte("test_merch_n1;" + orderDate))
	return hex.EncodeToString(mac.Sum(nil))
}

func assertCauseIsArgumentError(t *testing.T, err *wayforpay.APIError) {
	t.Helper()
	var cause *wayforpay.ArgumentError
	if !errors.As(err.Unwrap(), &cause) {
		t.Fatalf("Unwrap() = %v (%T), want *ArgumentError", err.Unwrap(), err.Unwrap())
	}
}

func TestSendsCorrectRequestPayload(t *testing.T) {
	ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

	if _, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, ""); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return r.URL == "https://api.wayforpay.com/api" &&
			at(body, "transactionType") == "CURRENCY_RATES" &&
			at(body, "merchantAccount") == "test_merch_n1" &&
			at(body, "orderDate") == int64(ratesOrderDate) &&
			at(body, "apiVersion") == int64(1)
	})
}

func TestSignsRequestWithTheCorrectSignature(t *testing.T) {
	ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

	if _, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, ""); err != nil {
		t.Fatal(err)
	}

	expected := ratesSignature(secret, "1519885604")
	fake.AssertSent(func(r *httpclienttest.Request) bool { return at(sentBody(r), "merchantSignature") == expected })
}

func TestSignatureIsUnaffectedByCurrencyFilter(t *testing.T) {
	ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

	if _, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "USD"); err != nil {
		t.Fatal(err)
	}

	expected := ratesSignature(secret, "1519885604")
	fake.AssertSent(func(r *httpclienttest.Request) bool { return at(sentBody(r), "merchantSignature") == expected })
}

func TestCurrencyKeyOmittedWhenNotProvided(t *testing.T) {
	ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

	if _, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, ""); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool { return !isSet(sentBody(r), "currency") })
}

func TestCurrencyIsSentUppercased(t *testing.T) {
	ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

	if _, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "CHF"); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool { return at(sentBody(r), "currency") == "CHF" })

	if _, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "usd"); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool { return at(sentBody(r), "currency") == "USD" })
}

func TestReturnsAllRatesAsFloats(t *testing.T) {
	ctx, _ := fakeRates(t, fakeCurrencyRatesResponse())

	rates, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(rates.ByCurrency) != 15 || rates.ByCurrency["EUR"] != 29.76 || rates.ByCurrency["BTC"] != 192278 {
		t.Fatalf("rates = %#v", rates.ByCurrency)
	}
}

func TestRatesDateComesFromRATESDATENotOrderDate(t *testing.T) {
	ctx, _ := fakeRates(t, fakeCurrencyRatesResponse())

	rates, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")
	if err != nil {
		t.Fatal(err)
	}

	if rates.Date != 1519115604 || rates.Date == ratesOrderDate {
		t.Fatalf("date = %d", rates.Date)
	}
}

func TestCurrencyFilterReturnsExactlyTheRequestedCurrency(t *testing.T) {
	ctx, _ := fakeRates(t, fakeCurrencyRatesResponse())

	rates, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "USD")
	if err != nil {
		t.Fatal(err)
	}

	if want := map[string]float64{"USD": 26.45}; !reflect.DeepEqual(rates.ByCurrency, want) {
		t.Fatalf("rates = %#v, want %#v", rates.ByCurrency, want)
	}
}

func TestCurrencyFilterReturnsEmptyMapWhenCurrencyIsAbsentFromRATES(t *testing.T) {
	ctx, _ := fakeRates(t, fakeCurrencyRatesResponse())

	rates, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "ZZZ")
	if err != nil {
		t.Fatal(err)
	}

	if len(rates.ByCurrency) != 0 {
		t.Fatalf("rates = %#v", rates.ByCurrency)
	}
}

func TestMissingRATESReturnsEmptyMap(t *testing.T) {
	ctx, _ := fakeRates(t, ratesResponseWith(nil))

	rates, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(rates.ByCurrency) != 0 {
		t.Fatalf("rates = %#v", rates.ByCurrency)
	}
}

func TestNullRATESReturnsEmptyMap(t *testing.T) {
	ctx, _ := fakeRates(t, ratesResponseWith(map[string]any{"RATES": nil}))

	rates, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(rates.ByCurrency) != 0 {
		t.Fatalf("rates = %#v", rates.ByCurrency)
	}
}

func TestEmptyObjectRATESReturnsEmptyMap(t *testing.T) {
	ctx, _ := fakeRates(t, ratesResponseWith(map[string]any{"RATES": []any{}}))

	rates, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(rates.ByCurrency) != 0 {
		t.Fatalf("rates = %#v", rates.ByCurrency)
	}
}

func TestRATESAsANonArrayValueReturnsAPIError(t *testing.T) {
	ctx, _ := fakeRates(t, ratesResponseWith(map[string]any{"RATES": "oops"}))

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	assertAPIError(t, err, "Invalid RATES in currency rates response")
}

func TestANonNumericRateValueReturnsAPIError(t *testing.T) {
	ctx, _ := fakeRates(t, ratesResponseWith(map[string]any{"RATES": map[string]any{"USD": "26.45"}}))

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	assertAPIError(t, err, "Invalid RATES in currency rates response")
}

func TestAMalformedCurrencyCodeThatSurvivesNormalizationIsReturnedAsAPIError(t *testing.T) {
	ctx, _ := fakeRates(t, ratesResponseWith(map[string]any{"RATES": map[string]any{"US": 1.0}}))

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	apiErr := assertAPIError(t, err, "Malformed currency rates response")
	assertCauseIsArgumentError(t, apiErr)
}

func TestMissingRATESDATEReturnsAPIError(t *testing.T) {
	ctx, _ := fakeRates(t, map[string]any{"REASONCODE": 1100, "REASON": "OK", "RATES": map[string]any{"USD": 26.45}})

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	assertAPIError(t, err, "Missing or invalid RATESDATE in currency rates response")
}

func TestUppercaseREASONCODE1109MapsToFORMATERROR(t *testing.T) {
	ctx, _ := fakeRates(t, map[string]any{"REASONCODE": 1109, "REASON": "Format error"})

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	apiErr := assertAPIError(t, err, "Format error")
	if apiErr.Reason != wayforpay.ReasonFormatError {
		t.Errorf("reason = %v, want %v", apiErr.Reason, wayforpay.ReasonFormatError)
	}
	if want := map[string]any{"REASONCODE": int64(1109), "REASON": "Format error"}; !reflect.DeepEqual(apiErr.Response, want) {
		t.Errorf("response = %#v, want %#v", apiErr.Response, want)
	}
}

func TestUppercaseREASONCODE1124MapsToSIGNATUREMISMATCH(t *testing.T) {
	ctx, _ := fakeRates(t, map[string]any{"REASONCODE": 1124, "REASON": "Signature is wrong"})

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	apiErr := assertAPIError(t, err, "Signature is wrong")
	if apiErr.Reason != wayforpay.ReasonSignatureMismatch {
		t.Errorf("reason = %v, want %v", apiErr.Reason, wayforpay.ReasonSignatureMismatch)
	}
}

func TestUnknownREASONCODEReturnsAPIErrorWithZeroReasonCode(t *testing.T) {
	ctx, _ := fakeRates(t, map[string]any{"REASONCODE": 9999, "REASON": "Unknown failure"})

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	if apiErr := assertAPIError(t, err, "Unknown failure"); apiErr.Reason != 0 {
		t.Fatalf("reason = %v, want none", apiErr.Reason)
	}
}

func TestCamelCaseReasonCode1124IsAlsoTreatedAsAFailure(t *testing.T) {
	ctx, _ := fakeRates(t, map[string]any{"reasonCode": 1124, "reason": "Signature is wrong"})

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	assertAPIError(t, err, "Signature is wrong")
}

func TestResponseWithoutAnyReasonCodeReturnsAPIError(t *testing.T) {
	ctx, _ := fakeRates(t, map[string]any{"RATESDATE": 1519115604, "RATES": map[string]any{"USD": 26.45}})

	_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

	assertAPIError(t, err, "Currency rates request failed")
}

func TestNonStringREASONOnErrorResponseReturnsAPIErrorWithFallbackMessage(t *testing.T) {
	for name, reason := range map[string]any{
		"integer":      12345,
		"array":        []any{},
		"boolean":      false,
		"empty string": "",
	} {
		t.Run(name, func(t *testing.T) {
			ctx, _ := fakeRates(t, map[string]any{"REASONCODE": 1109, "REASON": reason})

			_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, "")

			apiErr := assertAPIError(t, err, "Currency rates request failed")
			if apiErr.Reason != wayforpay.ReasonFormatError {
				t.Errorf("reason = %v, want %v", apiErr.Reason, wayforpay.ReasonFormatError)
			}
		})
	}
}

func TestHTTP500ReturnsAPIErrorWithStatusInResponseData(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.Text("Internal Server Error").WithStatus(500))

	_, err := wayforpay.CurrencyRates(client.Context(), ratesOrderDate, "")

	apiErr := assertAPIError(t, err, "API request failed")
	if apiErr.Response["status"] != int64(500) {
		t.Fatalf("response = %#v", apiErr.Response)
	}
}

func TestNonJSON200ResponseReturnsAPIError(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.Text("<html>Not JSON</html>"))

	_, err := wayforpay.CurrencyRates(client.Context(), ratesOrderDate, "")

	assertAPIError(t, err, "Malformed currency rates response")
}

func TestInfiniteRateValueInRawResponseReturnsAPIError(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.Text(`{"REASONCODE":1100,"RATESDATE":1519115604,"RATES":{"USD":1e400}}`))

	_, err := wayforpay.CurrencyRates(client.Context(), ratesOrderDate, "")

	var apiErr *wayforpay.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v (%T), want *APIError", err, err)
	}
	assertCauseIsArgumentError(t, apiErr)
}

func TestOrderDateZeroReturnsArgumentErrorAndSendsNothing(t *testing.T) {
	ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

	_, err := wayforpay.CurrencyRates(ctx, 0, "")

	assertArgumentError(t, err, "orderDate must be a positive unix timestamp")
	fake.AssertNothingSent()
}

func TestNegativeOrderDateReturnsArgumentErrorAndSendsNothing(t *testing.T) {
	ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

	_, err := wayforpay.CurrencyRates(ctx, -1, "")

	assertArgumentError(t, err, "orderDate must be a positive unix timestamp")
	fake.AssertNothingSent()
}

func TestInvalidCurrencyCodesReturnArgumentErrorAndSendNothing(t *testing.T) {
	for _, invalid := range []string{"us", "US D", "USDT", "USD\n"} {
		t.Run(invalid, func(t *testing.T) {
			ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

			_, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, invalid)

			assertArgumentError(t, err, "Currency must be a 3-letter code")
			fake.AssertNothingSent()
		})
	}
}

func TestValidThreeLetterCurrencyCodesAreAccepted(t *testing.T) {
	for _, valid := range []string{"BTC", "CHF"} {
		t.Run(valid, func(t *testing.T) {
			ctx, fake := fakeRates(t, fakeCurrencyRatesResponse())

			if _, err := wayforpay.CurrencyRates(ctx, ratesOrderDate, valid); err != nil {
				t.Fatal(err)
			}

			fake.AssertSent(func(r *httpclienttest.Request) bool { return at(sentBody(r), "currency") == valid })
		})
	}
}
