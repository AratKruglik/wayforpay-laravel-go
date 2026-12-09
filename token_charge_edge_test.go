package wayforpay_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func qaTokenSaleTransaction(client *wayforpay.Client) wayforpay.Transaction {
	return wayforpay.Transaction{
		OrderReference: "ORD_QA_TOKEN_SALE", Amount: 100, Currency: "UAH", OrderDate: 1415379863,
		Products: []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}},
		Client:   client,
	}
}

func qaTokenHoldTransaction(holdTimeout int) wayforpay.Transaction {
	return wayforpay.Transaction{
		OrderReference: "ORD_QA_TOKEN_HOLD", Amount: 100, Currency: "UAH", OrderDate: 1415379863,
		Products:    []wayforpay.Product{{Name: "Item", Price: 100, Count: 1}},
		HoldTimeout: holdTimeout,
	}
}

func TestChargeWithTokenIncludesServiceURLInPayloadWhenProvided(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	_, err := wayforpay.ChargeWithToken(client.Context(), qaTokenSaleTransaction(nil), wayforpay.CardToken{RecToken: tokenValue}, "https://example.com/callback")
	if err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return at(sentBody(r), "serviceUrl") == "https://example.com/callback"
	})
}

func TestHoldChargeWithTokenIncludesServiceURLInPayloadWhenProvided(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, waitingAuthResponse())

	_, err := wayforpay.HoldChargeWithToken(client.Context(), qaTokenHoldTransaction(604800), wayforpay.CardToken{RecToken: tokenValue}, "https://example.com/hold-callback")
	if err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return at(sentBody(r), "serviceUrl") == "https://example.com/hold-callback"
	})
}

func TestChargeWithTokenServiceURLIsMergedAfterSigningAndDoesNotChangeMerchantSignature(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())
	token := wayforpay.CardToken{RecToken: tokenValue}

	if _, err := wayforpay.ChargeWithToken(client.Context(), qaTokenSaleTransaction(nil), token, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := wayforpay.ChargeWithToken(client.Context(), qaTokenSaleTransaction(nil), token, "https://example.com/callback"); err != nil {
		t.Fatal(err)
	}

	fake.AssertSentCount(2)
	sent := fake.Sent()
	without, with := at(sentBody(sent[0]), "merchantSignature"), at(sentBody(sent[1]), "merchantSignature")
	if without == nil || without != with {
		t.Fatalf("signatures = %v and %v, want the same non-empty signature", without, with)
	}
}

func TestChargeWithTokenOmitsClientIPAddressAndClientFieldsEntirelyWhenNoClientIsPassed(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())

	_, err := wayforpay.ChargeWithToken(client.Context(), qaTokenSaleTransaction(nil), wayforpay.CardToken{RecToken: tokenValue}, "")
	if err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return !hasKey(body, "clientIpAddress") && !hasKey(body, "clientEmail") && !hasKey(body, "clientPhone")
	})
}

func TestChargeWithTokenMergesClientFieldsAndDefaultsClientIPAddressTo127001WithoutAnHTTPRequestContext(t *testing.T) {
	client, fake := fakeServer(t, nil, apiPattern, approvedResponse())
	payer := &wayforpay.Client{FirstName: "John", LastName: "Doe", Email: "john@example.com", Phone: "+380671234567"}

	_, err := wayforpay.ChargeWithToken(client.Context(), qaTokenSaleTransaction(payer), wayforpay.CardToken{RecToken: tokenValue}, "")
	if err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "clientEmail") == "john@example.com" && at(body, "clientIpAddress") == "127.0.0.1"
	})
}

func TestCardTokenAcceptsATokenExactlyAtThe255CharacterMaxLengthBoundary(t *testing.T) {
	token := wayforpay.CardToken{RecToken: strings.Repeat("a", 255)}

	assertValid(t, token)
	if got, want := wayforpay.FieldsJSON(token), `{"recToken":"`+token.RecToken+`"}`; got != want {
		t.Fatalf("fields = %s, want %s", got, want)
	}
}

func TestCardTokenMaskNeverContainsTheRawTokenForALongToken(t *testing.T) {
	shown := fmt.Sprintf("%+v", wayforpay.CardToken{RecToken: tokenValue})

	if strings.Contains(shown, tokenValue) {
		t.Fatalf("%q contains the raw token", shown)
	}
}

func TestCardTokenMaskAtThe11CharacterBoundaryPartiallyMasksWithoutLeakingTheRawToken(t *testing.T) {
	shown := fmt.Sprintf("%+v", wayforpay.CardToken{RecToken: "abcdefghijk"})

	if !strings.Contains(shown, "abcdef*hijk") || strings.Contains(shown, "abcdefghijk") {
		t.Fatalf("shown = %q, want abcdef*hijk", shown)
	}
}

func TestCardTokenMaskAtThe10CharacterBoundaryFullyMasks(t *testing.T) {
	shown := fmt.Sprintf("%+v", wayforpay.CardToken{RecToken: "abcdefghij"})

	if !strings.Contains(shown, strings.Repeat("*", 10)) || strings.Contains(shown, "abc") {
		t.Fatalf("shown = %q, want ten asterisks", shown)
	}
}

func TestHoldChargeWithTokenDoesNotFailOnPendingReasonCode1131(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{"transactionStatus": "InProcessing", "reasonCode": 1131}))

	response, err := wayforpay.HoldChargeWithToken(client.Context(), qaTokenHoldTransaction(604800), wayforpay.CardToken{RecToken: tokenValue}, "")
	if err != nil {
		t.Fatal(err)
	}

	if response["reasonCode"] != int64(1131) {
		t.Fatalf("response = %#v", response)
	}
}

func TestHoldChargeWithTokenDoesNotFailOnPendingReasonCode5100(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, httpclienttest.JSON(map[string]any{"transactionStatus": "InProcessing", "reasonCode": 5100}))

	response, err := wayforpay.HoldChargeWithToken(client.Context(), qaTokenHoldTransaction(604800), wayforpay.CardToken{RecToken: tokenValue}, "")
	if err != nil {
		t.Fatal(err)
	}

	if response["reasonCode"] != int64(5100) {
		t.Fatalf("response = %#v", response)
	}
}

func TestHoldChargeWithTokenDoesNotReturnArgumentErrorWhenTransactionCarriesHoldTimeout(t *testing.T) {
	client, _ := fakeServer(t, nil, apiPattern, waitingAuthResponse())

	response, err := wayforpay.HoldChargeWithToken(client.Context(), qaTokenHoldTransaction(604800), wayforpay.CardToken{RecToken: tokenValue}, "")
	if err != nil {
		t.Fatal(err)
	}

	if response["reasonCode"] != int64(5105) {
		t.Fatalf("response = %#v", response)
	}
}
