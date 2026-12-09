# 6. Dual authentication modes (HMAC and `merchantPassword`)

## Context

WayForPay authenticates its operations in two ways:

1. **HMAC-MD5 `merchantSignature`** for most operations (purchase, charge, refund, settle, status, invoices, P2P, verify, MMS) sent to `https://api.wayforpay.com/api` and `https://api.wayforpay.com/mms/`.
2. **The secret key as `merchantPassword`** for the recurring-payment API (`SuspendRecurring`, `ResumeRecurring`, `RemoveRecurring`) at `https://api.wayforpay.com/regularApi`.

The API dictates this split; the regular API does not accept an HMAC signature. `MerchantInfo` is a third case: it sends the sub-merchant's `secretKey` in the body and no signature.

## Alternatives Considered

### 1. One authentication strategy

- **Cons:** impossible, the endpoints differ.

### 2. A separate type per mode

- **Cons:** splits related payment operations across types and adds wiring.

### 3. One package that picks the mode per operation (chosen)

- **Pros:** one API surface; the authentication mode is an implementation detail.

## Decision

HMAC operations compute a signature with the matching `signer.forX` method and send it through `Package.post`. The three recurring operations go through `Package.regular`, which puts `merchantPassword` (the configured secret key) into the JSON body and posts it to the regular API URL.

## Consequences

- Callers use one set of functions for everything.
- The secret key travels in the body of the recurring requests. That is WayForPay's protocol, protected only by TLS.
- If WayForPay moves the regular API to HMAC, `Package.regular` is the one place to change.
- `Config` and the signer keep the secret key out of `fmt` and `slog` output (ADR 0019).
