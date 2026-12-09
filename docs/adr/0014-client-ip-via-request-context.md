# 14. Client IP via the request context

## Context

`Charge` and the other charge functions send `clientIpAddress` when the transaction has a `Client`, for WayForPay's fraud scoring. The package's functions take a `context.Context` and have no access to the HTTP request, and they are called from handlers, jobs, listeners and commands alike.

## Decision

`CaptureClientIP` is a middleware that `Package.Register` appends to the `web` and `api` groups. It stores `r.IP()` with `context.WithValue` under an unexported key and passes the request on with `next(r.WithContext(ctx))`. `clientIP(ctx)` reads it back and falls back to `127.0.0.1`.

A context value was chosen over a package-level variable (shared across requests) and over an extra argument on every charge function (noise for callers who have no request).

## Consequences

- In a request through the `web` or `api` group, a charge sends the client's IP.
- In a command, job or listener the context has no such key, so the value is `127.0.0.1`. A job cannot send the address of the request that queued it, because the context value is not serialized with the job.
- Routes outside the `web` and `api` groups do not run the middleware; they also get `127.0.0.1`.
- The address is never logged by the package.
