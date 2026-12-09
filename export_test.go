package wayforpay

import (
	"context"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

type fielder interface{ fields() *wire.Array }

// FieldsJSON exposes the fields a value sends, encoded, to the external tests.
func FieldsJSON(v fielder) string { return string(wire.JSONEncode(v.fields())) }

// Products exposes Transaction.products to the external tests.
func Products(tx Transaction) ([]Product, error) { return tx.products() }

// ConfigOf exposes the registered Config to the external tests.
func ConfigOf(ctx context.Context) Config { return from(ctx).cfg }

// ClientIP exposes clientIP to the external tests.
func ClientIP(ctx context.Context) string { return clientIP(ctx) }

// Plain exposes plain to the external tests.
func Plain(v any) any { return plain(v) }

// ResponseSignature exposes the webhook acknowledgment signature to the external tests.
func ResponseSignature(key, orderReference, status string, time int64) string {
	return signer{key}.forResponse(orderReference, status, time)
}

// VerifiesAsServiceURL reports whether data's merchantSignature verifies over the webhook fields, without the SEC-11 check.
func VerifiesAsServiceURL(key string, data map[string]any) bool {
	fields := make([]any, len(webhookSignatureFields))
	for i, field := range webhookSignatureFields {
		fields[i] = data[field]
	}
	return signer{key}.verify(fields, wire.String(data["merchantSignature"]))
}
