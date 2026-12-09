# 5. Event-driven webhook processing with a signed acknowledgment

## Context

WayForPay posts payment status updates to the merchant's `serviceUrl`. The merchant has to check that the call is authentic, process the status, and answer with a signed acknowledgment; without it WayForPay retries. The package must verify and acknowledge, and leave the business logic to the application.

## Alternatives Considered

### 1. A registered callback function

- **Cons:** one handler; no queueing; does not use the framework's event system.

### 2. An interface the application implements

- **Cons:** rigid; one implementation per application.

### 3. A framework event (chosen)

- **Pros:** any number of listeners; `laravel.ListenQueued` handles slow work; testable with `eventtest`.
- **Cons:** the application has to know the event type.

## Decision

1. `Webhook` (an `http.Handler` the application mounts with `route.Handle`, ADR 0016) calls `HandleWebhookRequest`, which decodes the raw body and calls `HandleWebhook`.
2. `HandleWebhook` checks the required fields (`merchantAccount`, `orderReference`, `transactionStatus`, `merchantSignature`): each must be a non-empty scalar, or the call fails with an `*APIError` `Missing required webhook field: <name>`.
3. It verifies the signature in constant time (ADR 0003, ADR 0019).
4. It dispatches `CallbackReceived{Data}` with the decoded payload (ADR 0012).
5. It returns an `Acknowledgment{OrderReference, Status: "accept", Time, Signature}`, with the time from `date.Now(ctx)`.

`Webhook` answers 200 with the acknowledgment, 403 `{"status":"error","message":"Invalid signature"}` for a signature mismatch, 400 `{"status":"error","message":...}` for an `*APIError`, and for any other error it calls `laravel.Report` and answers 500 `{"message":"Server Error"}`.

The body is decoded from its raw bytes by content type (ADR 0016), which keeps input middleware such as `TrimStrings` from changing signed values, and a body that cannot be parsed is treated as empty, so the answer is the missing-field error.

```go
func MarkOrderPaid(ctx context.Context, e wayforpay.CallbackReceived) error {
	if e.Data["transactionStatus"] == "Approved" { /* update the order */ }
	return nil
}
```

## Consequences

- The package owns security and protocol; the application owns the business logic.
- Several listeners can react independently, and queued listeners work (ADR 0012).
- The payload is a `map[string]any`, so the application interprets the fields.
- A listener's error stops the acknowledgment: `HandleWebhook` returns it as it is, and WayForPay gets 500 and retries. A listener that returns an `*APIError` or `ErrSignatureMismatch` gets 400 or 403 instead.
- With no listener registered the webhook is still acknowledged. The README tells applications to register one and to verify amount and currency against the order.
