package wayforpay

import (
	"crypto/hmac"
	"crypto/md5"
	"encoding/hex"
	"strings"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

// signer computes WayForPay signatures: HMAC-MD5 of the fields joined with ";".
type signer struct {
	key string
}

func (s signer) sign(fields ...any) string {
	mac := hmac.New(md5.New, []byte(s.key))
	mac.Write([]byte(wire.Join(";", fields)))
	return hex.EncodeToString(mac.Sum(nil))
}

// verify never succeeds with a blank key (SEC-01): anyone could sign with it.
func (s signer) verify(fields []any, signature string) bool {
	if strings.TrimSpace(s.key) == "" {
		return false
	}
	return hmac.Equal([]byte(s.sign(fields...)), []byte(signature))
}

func (s signer) pick(data *wire.Array, keys ...string) string {
	return s.sign(values(data, keys...)...)
}

func (s signer) forPurchase(data *wire.Array) string {
	return s.sign(append(values(data, "merchantAccount", "merchantDomainName", "orderReference", "orderDate", "amount", "currency"),
		productFields(data)...)...)
}

func (s signer) forCharge(data *wire.Array) string {
	fields := values(data, "merchantAccount", "merchantDomainName", "orderReference", "orderDate", "amount", "currency")
	if card, _ := data.Get("card"); card != nil {
		fields = append(fields, values(data, "card", "expMonth", "expYear", "cardCvv", "cardHolder")...)
	}
	return s.sign(append(fields, productFields(data)...)...)
}

func (s signer) forRefund(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "orderReference", "amount", "currency")
}

func (s signer) forCheckStatus(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "orderReference")
}

func (s signer) forCurrencyRates(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "orderDate")
}

func (s signer) forRemoveInvoice(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "orderReference")
}

func (s signer) forP2PCredit(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "orderReference", "amount", "currency", "cardBeneficiary", "rec2Token")
}

func (s signer) forSettle(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "orderReference", "amount", "currency")
}

func (s signer) forVerify(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "merchantDomainName", "orderReference", "amount", "currency")
}

func (s signer) forServiceURL(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "orderReference", "amount", "currency", "authCode", "cardPan", "transactionStatus", "reasonCode")
}

func (s signer) forResponse(orderReference, status string, time int64) string {
	return s.sign(orderReference, status, time)
}

func (s signer) forAddPartner(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "partnerCode", "phone", "email")
}

func (s signer) forPartnerInfo(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "partnerCode")
}

func (s signer) forAddMerchant(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "site", "phone", "email")
}

func (s signer) forMerchantBalance(data *wire.Array) string {
	return s.pick(data, "merchantAccount")
}

func (s signer) forP2PAccount(data *wire.Array) string {
	return s.pick(data, "merchantAccount", "orderReference", "amount", "currency", "iban", "okpo", "accountName")
}

func values(data *wire.Array, keys ...string) []any {
	out := make([]any, len(keys))
	for i, key := range keys {
		out[i], _ = data.Get(key)
	}
	return out
}

func productFields(data *wire.Array) []any {
	out := make([]any, 0, 3)
	for _, key := range []string{"productName", "productCount", "productPrice"} {
		v, _ := data.Get(key)
		out = append(out, wire.Join(";", listValues(v)))
	}
	return out
}

func listValues(v any) []any {
	switch v := v.(type) {
	case []any:
		return v
	case *wire.Array:
		out := make([]any, 0, v.Len())
		for _, key := range v.Keys() {
			item, _ := v.Get(key)
			out = append(out, item)
		}
		return out
	default:
		return nil
	}
}
