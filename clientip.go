package wayforpay

import (
	"context"

	"go.laravel.com/web"
)

type clientIPKey struct{}

// CaptureClientIP records the client's IP address for the forms that send it
// to WayForPay. [Package.Register] adds it to the web and API middleware.
type CaptureClientIP struct{}

// Handle stores r's client IP in the request context.
func (CaptureClientIP) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(context.WithValue(r.Context(), clientIPKey{}, r.IP())))
}

// clientIP falls back to 127.0.0.1 outside a request, such as in a job or command (ADR 0014).
func clientIP(ctx context.Context) string {
	if ip, ok := ctx.Value(clientIPKey{}).(string); ok && ip != "" {
		return ip
	}
	return "127.0.0.1"
}
