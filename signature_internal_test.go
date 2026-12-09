package wayforpay

import (
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"os"
	"testing"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

const testKey = "flk3409refn54t54t*FNJRET"

func arr(pairs ...any) *wire.Array {
	a := &wire.Array{}
	for i := 0; i+1 < len(pairs); i += 2 {
		a.Set(pairs[i].(string), pairs[i+1])
	}
	return a
}

func hmacMD5(message, key string) string {
	mac := hmac.New(md5.New, []byte(key))
	mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestSignaturesMatchFixtures(t *testing.T) {
	raw, err := os.ReadFile("testdata/fixtures/signatures.json")
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := wire.JSONDecode(raw)
	if !ok {
		t.Fatal("signatures.json is not JSON")
	}
	rows := decoded.([]any)
	if len(rows) != 58 {
		t.Fatalf("signatures.json has %d rows, want 58", len(rows))
	}

	s := signer{key: testKey}
	methods := map[string]func(*wire.Array) string{
		"forPurchase":        s.forPurchase,
		"forRefund":          s.forRefund,
		"forCheckStatus":     s.forCheckStatus,
		"forCurrencyRates":   s.forCurrencyRates,
		"forRemoveInvoice":   s.forRemoveInvoice,
		"forP2PCredit":       s.forP2PCredit,
		"forSettle":          s.forSettle,
		"forVerify":          s.forVerify,
		"forCharge":          s.forCharge,
		"forServiceURL":      s.forServiceURL,
		"forAddPartner":      s.forAddPartner,
		"forPartnerInfo":     s.forPartnerInfo,
		"forUpdatePartner":   s.forPartnerInfo,
		"forAddMerchant":     s.forAddMerchant,
		"forMerchantBalance": s.forMerchantBalance,
		"forP2PAccount":      s.forP2PAccount,
	}
	for _, r := range rows {
		row := r.(*wire.Array)
		method, _ := row.Get("method")
		data, _ := row.Get("data")
		expected, _ := row.Get("expected")

		var got string
		switch method {
		case "sign":
			got = s.sign(data.([]any)...)
		case "forResponse":
			d := data.(*wire.Array)
			ref, _ := d.Get("orderReference")
			status, _ := d.Get("status")
			time, _ := d.Get("time")
			got = s.forResponse(ref.(string), status.(string), time.(int64))
		default:
			sign, known := methods[method.(string)]
			if !known {
				t.Fatalf("signatures.json has a row for an unknown method %v", method)
			}
			fields, isArray := data.(*wire.Array)
			if !isArray {
				fields = &wire.Array{}
			}
			got = sign(fields)
		}
		if got != expected {
			t.Errorf("%v(%s) = %s, want %s", method, wire.JSONEncode(data), got, expected)
		}
	}
}

func TestItGeneratesCorrectSignatureForPurchase(t *testing.T) {
	data := arr("merchantAccount", "test_merch_n1", "merchantDomainName", "www.market.ua", "orderReference", "DH783023",
		"orderDate", int64(1415379863), "amount", 1547.36, "currency", "UAH",
		"productName", []any{"Процесор Intel Core i5-4670 3.4GHz", "Пам'ять Kingston DDR3-1600 4096MB PC3-12800"},
		"productCount", []any{int64(1), int64(1)}, "productPrice", []any{int64(1000), 547.36})
	if got := (signer{key: testKey}).forPurchase(data); got != "ee828f71ed93441c07eb3eef67762a5c" {
		t.Errorf("got %s", got)
	}
}

func TestMMSSignaturesUseTheirFields(t *testing.T) {
	s := signer{key: testKey}
	cases := []struct {
		name, got, message string
	}{
		{"addPartner", s.forAddPartner(arr("merchantAccount", "test_merch_n1", "partnerCode", "partner_001", "phone", "+380501234567", "email", "partner@example.com")), "test_merch_n1;partner_001;+380501234567;partner@example.com"},
		{"partnerInfo", s.forPartnerInfo(arr("merchantAccount", "test_merch_n1", "partnerCode", "partner_001")), "test_merch_n1;partner_001"},
		{"addMerchant", s.forAddMerchant(arr("merchantAccount", "test_merch_n1", "site", "https://shop.com", "phone", "+380501234567", "email", "shop@example.com")), "test_merch_n1;https://shop.com;+380501234567;shop@example.com"},
		{"merchantBalance", s.forMerchantBalance(arr("merchantAccount", "test_merch_n1")), "test_merch_n1"},
		{"settle", s.forSettle(arr("merchantAccount", "test_merch_n1", "orderReference", "ORD_AUTH", "amount", 60.0, "currency", "UAH")), "test_merch_n1;ORD_AUTH;60;UAH"},
		{"p2pAccount", s.forP2PAccount(arr("merchantAccount", "test_merch_n1", "orderReference", "ORD_P2P_001", "amount", 1500.0, "currency", "UAH", "iban", "UA213223130000026007233566001", "okpo", "12345678", "accountName", "Test Receiver")), "test_merch_n1;ORD_P2P_001;1500;UAH;UA213223130000026007233566001;12345678;Test Receiver"},
		{"currencyRates", s.forCurrencyRates(arr("merchantAccount", "test_merch_n1", "orderDate", int64(1519885604), "currency", "USD")), "test_merch_n1;1519885604"},
	}
	for _, tc := range cases {
		if want := hmacMD5(tc.message, testKey); tc.got != want {
			t.Errorf("%s = %s, want %s", tc.name, tc.got, want)
		}
	}
}

func chargeBase(extra ...any) *wire.Array {
	base := arr("merchantAccount", "test_merch_n1", "merchantDomainName", "www.market.ua", "orderReference", "ORD_HOLD_002",
		"orderDate", int64(1415379863), "amount", 100.0, "currency", "UAH",
		"productName", []any{"Item"}, "productCount", []any{int64(1)}, "productPrice", []any{100.0})
	base.Merge(arr(extra...))
	return base
}

func TestSignaturesIgnoreFieldsTheyDoNotSign(t *testing.T) {
	s := signer{key: testKey}
	hold := []any{"merchantTransactionType", "AUTH", "holdTimeout", int64(604800)}
	card := []any{"card", "4111111111111111", "expMonth", "12", "expYear", "25", "cardCvv", "123", "cardHolder", "John Doe"}

	if s.forPurchase(chargeBase(hold...)) != s.forPurchase(chargeBase()) {
		t.Error("purchase signature changed with merchantTransactionType and holdTimeout")
	}
	if s.forCharge(chargeBase(append(card, hold...)...)) != s.forCharge(chargeBase(card...)) {
		t.Error("charge signature changed with merchantTransactionType and holdTimeout")
	}
	if s.forCharge(chargeBase("recToken", "tok_xyz789")) != s.forCharge(chargeBase()) {
		t.Error("charge signature changed with recToken")
	}
	if s.forCharge(chargeBase(card...)) == s.forCharge(chargeBase("recToken", "tok_abc123")) {
		t.Error("card and token charges share a signature")
	}
	tokenWant := s.sign("test_merch_n1", "www.market.ua", "ORD_HOLD_002", int64(1415379863), 100.0, "UAH", "Item", "1", "100")
	if got := s.forCharge(chargeBase("recToken", "tok_abc123")); got != tokenWant {
		t.Errorf("token charge = %s, want the 9-value formula %s", got, tokenWant)
	}
	settle := arr("merchantAccount", "test_merch_n1", "orderReference", "ORD_AUTH", "amount", 60.0, "currency", "UAH")
	withProducts := arr("merchantAccount", "test_merch_n1", "orderReference", "ORD_AUTH", "amount", 60.0, "currency", "UAH", "productName", []any{"Item"})
	if s.forSettle(settle) != s.forSettle(withProducts) {
		t.Error("settle signature changed with products")
	}
}

func TestItVerifiesCorrectSignature(t *testing.T) {
	s := signer{key: "secret"}
	fields := []any{"data1", "data2"}
	if !s.verify(fields, s.sign(fields...)) {
		t.Fatal("correct signature rejected")
	}
}

func TestItFailsInvalidSignature(t *testing.T) {
	if (signer{key: "secret"}).verify([]any{"data1", "data2"}, "invalid") {
		t.Fatal("invalid signature accepted")
	}
}

func TestVerifyNeverSucceedsWithABlankKey(t *testing.T) {
	for _, key := range []string{"", "  ", "\t\n"} {
		s := signer{key: key}
		fields := []any{"data1", "data2"}
		if s.verify(fields, s.sign(fields...)) {
			t.Errorf("key %q verified its own signature", key)
		}
	}
}
