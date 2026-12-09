package wayforpay

import (
	"context"
	"fmt"

	"go.laravel.com/httpclient"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

const (
	apiURL        = "https://api.wayforpay.com/api"
	regularAPIURL = "https://api.wayforpay.com/regularApi"
	mmsURL        = "https://api.wayforpay.com/mms/"
)

// post sends body as JSON and parses the reply; prefix is "API" or "MMS API" for error messages.
func (p *Package) post(ctx context.Context, url, prefix string, body *wire.Array) (map[string]any, error) {
	res, err := p.send(ctx, url, prefix, body)
	if err != nil {
		return nil, err
	}
	return parseResponse(res, prefix)
}

func (p *Package) send(ctx context.Context, url, prefix string, body *wire.Array) (*httpclient.Response, error) {
	res, err := httpclient.Timeout(p.cfg.Timeout).Body(wire.JSONEncode(body), "application/json").Post(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("wayforpay: send %s request: %w", prefix, err)
	}
	return res, nil
}

func (p *Package) signer() signer { return signer{key: p.cfg.SecretKey} }

// parseResponse decodes a WayForPay reply and turns a failed status or a failing reason code into an *APIError.
func parseResponse(res *httpclient.Response, prefix string) (map[string]any, error) {
	if err := failed(res, prefix); err != nil {
		return nil, err
	}

	decoded, _ := wire.JSONDecode(res.Body)
	object, ok := decoded.(*wire.Array)
	if !ok {
		return nil, &UnexpectedResponseError{Message: prefix + " response is not a JSON object"}
	}
	data := plain(object).(map[string]any)

	if raw := data["reasonCode"]; raw != nil {
		code, known := ParseReasonCode(wire.Int(raw))
		if known && !code.IsSuccess() && !code.IsPending() {
			message, isString := data["reason"].(string)
			if !isString {
				message = code.Description()
			}
			return nil, &APIError{Message: message, Reason: code, Response: data}
		}
	}

	return data, nil
}

func failed(res *httpclient.Response, prefix string) error {
	if res.Status < 400 {
		return nil
	}
	return &APIError{
		Message:  prefix + " request failed",
		Response: map[string]any{"status": int64(res.Status), "body": string(res.Body)},
	}
}

// arrayOf builds an ordered array from key, value pairs.
func arrayOf(pairs ...any) *wire.Array {
	a := &wire.Array{}
	for i := 0; i+1 < len(pairs); i += 2 {
		a.Set(pairs[i].(string), pairs[i+1])
	}
	return a
}

// plain turns decoded JSON into map[string]any and []any values.
func plain(v any) any {
	switch v := v.(type) {
	case *wire.Array:
		m := make(map[string]any, v.Len())
		for _, key := range v.Keys() {
			item, _ := v.Get(key)
			m[key] = plain(item)
		}
		return m
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = plain(item)
		}
		return out
	default:
		return v
	}
}
