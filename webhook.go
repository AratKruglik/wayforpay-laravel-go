package wayforpay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/event"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

var (
	webhookRequiredFields  = []string{"merchantAccount", "orderReference", "transactionStatus", "merchantSignature"}
	webhookSignatureFields = []string{"merchantAccount", "orderReference", "amount", "currency", "authCode", "cardPan", "transactionStatus", "reasonCode"}
)

// CallbackReceived is dispatched for every webhook whose signature verifies.
// Data holds the payload as received: strings, int64, float64, bool, nil,
// map[string]any and []any.
type CallbackReceived struct {
	Data map[string]any
}

// Acknowledgment is the signed reply WayForPay expects to a webhook.
type Acknowledgment struct {
	OrderReference string `json:"orderReference"`
	Status         string `json:"status"`
	Time           int64  `json:"time"`
	Signature      string `json:"signature"`
}

// Webhook answers WayForPay's service URL calls:
//
//	route.Handle("POST /wayforpay/callback", wayforpay.Webhook)
//
// A malformed payload gets 400, a bad signature 403, and any other error,
// including one a CallbackReceived listener returns, is reported and gets 500.
// A listener may return an *APIError or ErrSignatureMismatch to get 400 or 403.
var Webhook http.Handler = http.HandlerFunc(serveWebhook)

func serveWebhook(w http.ResponseWriter, r *http.Request) {
	ack, err := HandleWebhookRequest(r)
	var apiErr *APIError
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, arrayOf("orderReference", ack.OrderReference, "status", ack.Status, "time", ack.Time, "signature", ack.Signature))
	case errors.Is(err, ErrSignatureMismatch):
		writeJSON(w, http.StatusForbidden, arrayOf("status", "error", "message", "Invalid signature"))
	case errors.As(err, &apiErr):
		writeJSON(w, http.StatusBadRequest, arrayOf("status", "error", "message", apiErr.Message))
	default:
		laravel.Report(r.Context(), err)
		writeJSON(w, http.StatusInternalServerError, arrayOf("message", "Server Error"))
	}
}

func writeJSON(w http.ResponseWriter, status int, body *wire.Array) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(wire.JSONEncode(body)) // the client is gone if this fails; nothing is left to tell it
}

// HandleWebhookRequest reads a webhook from r, whose context must carry the
// application, as a route handler's does. It accepts a JSON body, a form, and a
// form whose only field name is the JSON body.
func HandleWebhookRequest(r *http.Request) (Acknowledgment, error) {
	ctx := r.Context()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return Acknowledgment{}, fmt.Errorf("wayforpay: read webhook body: %w", err)
	}
	return HandleWebhook(ctx, plain(decodeWebhook(raw, r.Header.Get("Content-Type"), config.From(ctx).Server.MaxInputVars)).(map[string]any))
}

func decodeWebhook(raw []byte, contentType string, maxVars int) *wire.Array {
	form := &wire.Array{}
	switch mediaType, _, _ := mime.ParseMediaType(contentType); mediaType {
	case "application/x-www-form-urlencoded":
		form = wire.ParseQuery(raw, maxVars)
	case "multipart/form-data":
		form = wire.ParseMultipart(raw, contentType, maxVars)
	}
	if _, ok := form.Get("merchantAccount"); ok {
		return form
	}
	if decoded, ok := decodedObject(raw); ok {
		return decoded
	}
	if keys := form.Keys(); len(keys) > 0 {
		if decoded, ok := decodedObject([]byte(keys[0])); ok {
			return decoded
		}
	}
	return form
}

// decodedObject treats a JSON list as an object with no fields.
func decodedObject(raw []byte) (*wire.Array, bool) {
	decoded, ok := wire.JSONDecode(raw)
	if !ok {
		return nil, false
	}
	switch v := decoded.(type) {
	case *wire.Array:
		return v, true
	case []any:
		return &wire.Array{}, true
	}
	return nil, false
}

// HandleWebhook verifies a webhook payload, dispatches CallbackReceived and
// returns the acknowledgment to send back. A listener's error is returned
// as is.
func HandleWebhook(ctx context.Context, data map[string]any) (Acknowledgment, error) {
	p := from(ctx)
	for _, field := range webhookRequiredFields {
		if !isScalar(data[field]) || data[field] == "" {
			return Acknowledgment{}, &APIError{Message: "Missing required webhook field: " + field}
		}
	}
	fields := make([]any, len(webhookSignatureFields))
	for i, field := range webhookSignatureFields {
		value := data[field]
		if !isScalar(value) && value != nil {
			return Acknowledgment{}, &APIError{Message: "Invalid webhook field: " + field}
		}
		// SEC-11: a field holding ";" could shift the signed string so that another signature, such as a form's, verifies.
		if field != "orderReference" && strings.Contains(wire.String(value), ";") {
			return Acknowledgment{}, ErrSignatureMismatch
		}
		fields[i] = value
	}
	if !p.signer().verify(fields, wire.String(data["merchantSignature"])) {
		return Acknowledgment{}, ErrSignatureMismatch
	}
	if err := event.Dispatch(ctx, CallbackReceived{Data: data}); err != nil {
		return Acknowledgment{}, err
	}
	orderReference := wire.String(data["orderReference"])
	now := date.Now(ctx).Unix()
	return Acknowledgment{
		OrderReference: orderReference,
		Status:         "accept",
		Time:           now,
		Signature:      p.signer().forResponse(orderReference, "accept", now),
	}, nil
}

func isScalar(v any) bool {
	switch v.(type) {
	case string, int, int64, float64, bool:
		return true
	}
	return false
}
