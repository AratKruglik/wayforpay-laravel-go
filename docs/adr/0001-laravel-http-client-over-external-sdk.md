# 1. Use the framework HTTP client instead of an external SDK

## Context

The package talks to `https://api.wayforpay.com` (and `secure.wayforpay.com` for the browser forms). WayForPay publishes its own SDKs, and any Go HTTP client would do the job. The deciding forces are testability and the cost of a second HTTP stack in an application that already has one.

## Alternatives Considered

### 1. An external SDK or a separate HTTP client (`net/http` with our own transport)

- **Pros:** full control over the transport.
- **Cons:** a second dependency tree and configuration next to the framework's client; `httpclienttest` could not intercept the requests, so every application test would need its own server or mock layer.

### 2. `go.laravel.com/httpclient` (chosen)

- **Pros:** no dependency beyond the framework; `httpclienttest.New` and `PreventStrayRequests` work for every request the package sends; the framework's timeout and error types apply.
- **Cons:** couples the module to Laravel for Go, which is acceptable because it is a Laravel for Go package.

## Decision

Every JSON request goes through one method, `Package.post`, which sends `httpclient.Timeout(cfg.Timeout).Body(body, "application/json").Post(ctx, url)`. The body is encoded by the package's own JSON encoder and passed as raw bytes, never through `httpclient.JSON`: the framework's JSON encoder escapes differently, and the signed and sent bytes must be the ones the fixtures pin. The timeout is `WAYFORPAY_TIMEOUT` (30 seconds by default). Responses are decoded by the package's own decoder for the same reason, not with `res.JSON`.

Transport failures are returned wrapped, `fmt.Errorf("wayforpay: send %s request: %w", prefix, err)`, and are not turned into an `*APIError`, so a caller can tell "WayForPay refused" from "WayForPay was not reached". The package does not retry: a retried charge could be a second charge.

## Consequences

### Positive

- An application test fakes the gateway with `httpclienttest.New(client).Respond("api.wayforpay.com/api", ...)` and asserts on the exact request.
- The module's only dependency is the framework.

### Negative

- The module cannot be used outside Laravel for Go.
- Every WayForPay operation is implemented by hand and needs maintenance when the API changes.
