package wayforpay_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func renderings(t *testing.T, v any) []string {
	t.Helper()
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Info("x", "v", v)
	var jsonBuf bytes.Buffer
	slog.New(slog.NewJSONHandler(&jsonBuf, nil)).Info("x", "v", v)
	marshaled, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return []string{
		fmt.Sprintf("%v", v), fmt.Sprintf("%+v", v), fmt.Sprintf("%#v", v), fmt.Sprintf("%s", v),
		buf.String(), jsonBuf.String(), string(marshaled),
	}
}

func TestSensitiveValuesAreMaskedEverywhere(t *testing.T) {
	token := "550e8400-e29b-41d4-a716-446655440000"
	cases := []struct {
		name   string
		v      any
		secret []string
		mask   []string
	}{
		{"card", wayforpay.Card{Number: "4111-1111-1111-1111", ExpMonth: "12", ExpYear: "25", CVV: "987", Holder: "John"}, []string{"4111111111111111", "4111-1111", "987"}, []string{"************1111", "***"}},
		{"card token", wayforpay.CardToken{RecToken: token}, []string{token, "e29b-41d4-a716"}, []string{"550e84", "0000"}},
		{"short card token", wayforpay.CardToken{RecToken: "abc123"}, []string{"abc123"}, []string{"******"}},
		{"compensation card", wayforpay.CompensationCard{Number: visa, CVV: "987"}, []string{visa, "987"}, []string{"************1111"}},
		{"compensation account", wayforpay.CompensationAccount{IBAN: iban, OKPO: "12345678", Name: "Test"}, []string{iban, "12345678"}, []string{"UA21", "******78"}},
		{"account transfer", validTransfer(), []string{iban, "12345678"}, []string{"******78"}},
		{"partner", wayforpay.Partner{PartnerCode: "P1", CompensationCardToken: token}, []string{token, "e29b-41d4-a716"}, []string{"550e84"}},
		{"merchant", wayforpay.Merchant{Site: "https://shop.com", CompensationCardToken: token}, []string{token, "e29b-41d4-a716"}, []string{"550e84"}},
		{"partner update", wayforpay.PartnerUpdate{
			CompensationCardNumber: visa, CompensationCardCVV: "987", CompensationCardToken: token,
			CompensationAccount: "26007233566001", CompensationAccountIBAN: iban, CompensationAccountOKPO: "12345678",
		}, []string{visa, "987", token, "e29b-41d4-a716", iban, "12345678", "26007233566001"}, []string{"************1111", "550e84", "UA21", "******78", "**********6001"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			outputs := renderings(t, tc.v)
			for _, out := range outputs {
				for _, secret := range tc.secret {
					if strings.Contains(out, secret) {
						t.Errorf("%q leaks %q", out, secret)
					}
				}
			}
			for _, mask := range tc.mask {
				if !strings.Contains(outputs[1], mask) {
					t.Errorf("%%+v = %q lacks mask %q", outputs[1], mask)
				}
			}
		})
	}
}

func TestCompensationAccountMaskShowsIBANEnds(t *testing.T) {
	got := fmt.Sprintf("%+v", wayforpay.CompensationAccount{IBAN: iban, OKPO: "12345678", Name: "Test Company"})
	if !strings.Contains(got, "UA21*********************6001") || !strings.Contains(got, "******78") {
		t.Errorf("got %s", got)
	}
}
