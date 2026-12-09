# 12. The callback event is a plain struct

## Context

An application reacts to a verified webhook with one or more listeners. Some of that work is slow (stock, mail, accounting) and belongs in a queue. In Laravel for Go a queued listener is a function that turns the event into a job (`laravel.ListenQueued(func(e E) J)`), and the queue stores the job's fields as JSON.

## Decision

```go
type CallbackReceived struct {
	Data map[string]any
}
```

The event is a plain value type. `Data` holds the decoded payload exactly as `HandleWebhook` received it: strings, `int64`, `float64`, `bool`, `nil`, `map[string]any` and `[]any`, with whole JSON numbers kept as `int64`. The package does not define a job or implement queueing: an application that wants the work queued writes a job type with the few fields it needs and registers `laravel.ListenQueued` with a function that copies them out of `Data`.

A typed struct for the payload was considered and rejected: WayForPay adds fields over time and sends different ones per payment system, and a struct would drop what it does not name.

## Consequences

- Applications can register both inline (`laravel.Listen`) and queued listeners for the event.
- A queued job copies only the fields it needs, so the queue does not store the whole payload, which includes `cardPan` and, for a verification, a `recToken`.
- A listener's error stops the acknowledgment: `HandleWebhook` returns it unchanged, and `Webhook` answers 400 or 403 for an `*APIError` or `ErrSignatureMismatch` and 500 for anything else (ADR 0005).
- `Data` is a `map[string]any`, so the listener asserts the types it reads. The README shows how to read `amount`, which arrives as a string, an `int64` or a `float64`.
