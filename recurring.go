package wayforpay

import "context"

// SuspendRecurring pauses a regular payment.
func SuspendRecurring(ctx context.Context, orderReference string) (map[string]any, error) {
	return from(ctx).regular(ctx, "SUSPEND", orderReference)
}

// ResumeRecurring restarts a paused regular payment.
func ResumeRecurring(ctx context.Context, orderReference string) (map[string]any, error) {
	return from(ctx).regular(ctx, "RESUME", orderReference)
}

// RemoveRecurring cancels a regular payment.
func RemoveRecurring(ctx context.Context, orderReference string) (map[string]any, error) {
	return from(ctx).regular(ctx, "REMOVE", orderReference)
}

// regular authenticates with the secret key as merchantPassword, as regularApi requires (ADR 0006).
func (p *Package) regular(ctx context.Context, requestType, orderReference string) (map[string]any, error) {
	return p.post(ctx, regularAPIURL, "API", arrayOf(
		"requestType", requestType,
		"merchantAccount", p.cfg.MerchantAccount,
		"merchantPassword", p.cfg.SecretKey,
		"orderReference", orderReference,
	))
}
