# Architecture Decision Records

This directory holds the Architecture Decision Records (ADRs) of `wayforpay-laravel-go`, the WayForPay payment gateway package for Laravel for Go.

## Index

| ADR | Title | Status |
|-----|-------|--------|
| [ADR-0001](0001-laravel-http-client-over-external-sdk.md) | Use the framework HTTP client instead of an external SDK | Accepted |
| [ADR-0002](0002-purchase-returns-html-form.md) | `Purchase` returns an HTML form, not a URL | Accepted |
| [ADR-0003](0003-operation-specific-signature-generator.md) | One signature method per operation, in an unexported type | Accepted |
| [ADR-0004](0004-self-validating-structs.md) | Plain structs that validate themselves | Accepted |
| [ADR-0005](0005-event-driven-webhook-processing.md) | Event-driven webhook processing with a signed acknowledgment | Accepted |
| [ADR-0006](0006-dual-authentication-modes.md) | Dual authentication modes (HMAC and `merchantPassword`) | Accepted |
| [ADR-0007](0007-two-phase-holds-via-dedicated-functions.md) | Two-phase holds via dedicated `Hold*` functions | Accepted |
| [ADR-0008](0008-token-based-charging.md) | Token-based charging via `recToken` (merchant-initiated) | Accepted |
| [ADR-0009](0009-verify-is-a-browser-form-post.md) | `/verify` is a browser form-POST endpoint | Accepted |
| [ADR-0010](0010-currency-rates-result-type-and-local-response-parsing.md) | Currency rates: result type and local response parsing | Accepted |
| [ADR-0011](0011-go-types-instead-of-runtime-type-checks.md) | Go types instead of runtime type checks | Accepted |
| [ADR-0012](0012-callback-event-is-a-plain-struct.md) | The callback event is a plain struct | Accepted |
| [ADR-0013](0013-configuration-from-the-environment.md) | Configuration comes from the environment; there is no install command | Accepted |
| [ADR-0014](0014-client-ip-via-request-context.md) | Client IP via the request context | Accepted |
| [ADR-0015](0015-non-json-api-response.md) | Responses that are not a JSON object | Accepted |
| [ADR-0016](0016-webhook-is-a-standard-handler.md) | The webhook is a standard handler | Accepted |
| [ADR-0017](0017-package-functions-and-consumer-side-interfaces.md) | Package functions, with interfaces declared by the consumer | Accepted |
| [ADR-0018](0018-zero-value-means-not-set.md) | The zero value means "not set" | Accepted |
| [ADR-0019](0019-security-hardening.md) | Security hardening beyond the wire protocol | Accepted |
| [ADR-0020](0020-module-path-and-git-format.md) | Module path and git object format | Accepted |
