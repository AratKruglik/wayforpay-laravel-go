# 16. The webhook is a standard handler

## Context

The signature covers exact field values, so the webhook has to read the body as WayForPay sent it. A framework route such as `route.Post` reads and parses a form body before the handler runs, and its input middleware (`TrimStrings`, `ConvertEmptyStrings`) rewrites values. A `multipart/form-data` body would then arrive empty or changed.

## Decision

A `route.Handle` (standard `http.Handler`) route leaves the request body unread, so a `multipart/form-data` webhook reaches the handler as raw bytes, untouched by `TrimStrings` and `ConvertEmptyStrings`. Its `r.Context()` carries the application: `event.Dispatch` and `eventtest` work from it. `httpclient.Body(b, "application/json")` sends `b` byte for byte with that exact `Content-Type`, and middleware added with `app.Middleware` to the `api` group sees `r.IP()` and can pass a `context.WithValue` value to the handler.

`Webhook` is therefore an `http.Handler`, mounted with `route.Handle("POST /wayforpay/callback", wayforpay.Webhook)`, and `HandleWebhookRequest(r *http.Request)` reads `r.Body` itself and decodes it by `Content-Type`.

## Consequences

- Padded and empty strings reach the signature check and the event as sent.
- An application that mounts the handler with `route.Post` by mistake gets the framework's already-consumed body: a multipart webhook then has no fields, and the answer is 400 `Missing required webhook field: merchantAccount`, not a panic.
- The handler needs no framework-specific request type, so it can be tested with `net/http/httptest` as well as with the framework's test client.
