# 8. Token-based charging via `recToken` (merchant-initiated)

## Context

`Charge` and `HoldCharge` take a `Card` with the raw number and CVV. A merchant that saved a `recToken` (from a `RegularMode` transaction or from card verification) can charge or hold that card without the cardholder and without handling the card number, which keeps the application out of PCI DSS scope for this path. The business driver is a hold placed at a moment the application chooses, for example 24 hours before a booked event.

### Does WayForPay support AUTH with `recToken`?

WayForPay's documentation has no direct statement. Three documented facts imply it: on the CHARGE page `merchantTransactionType` is required with values `SALE` and `AUTH`; on the same page `recToken` is documented as the alternative to the card fields; and the tokenization page describes token withdrawal or "blocking" of funds, and blocking corresponds to AUTH. Sources: <https://wiki.wayforpay.com/en/view/852194> and <https://wiki.wayforpay.com/en/view/852175>. This is an inference, not a confirmed combination, and no sandbox run was made. `HoldChargeWithToken` ships as a working function, with that caveat repeated in the README; there is no code path that turns AUTH into SALE.

## Alternatives Considered

### 1. An open interface for the payable versus a closed choice of card or token

- **Pros of an exported interface:** an open, documented contract.
- **Cons:** it would expand the public API for one internal use site, and it would let third parties plug arbitrary payloads into a payment request. WayForPay presents CHARGE's payable as a closed choice ("card fields **or** `recToken`").
- **Decision:** an unexported `payable` interface (`Validate() error` and `fields()`) that only `Card` and `CardToken` satisfy, following the package's pattern of thin exported functions over one shared unexported method (`Charge`, `HoldCharge`, `ChargeWithToken` and `HoldChargeWithToken` over `Package.charge`).

### 2. `HoldChargeWithToken` ships as a working function (Variant A) versus failing immediately (Variant B)

- **Pros of Variant B:** a safer default, since it never attempts an unconfirmed API combination and cannot silently downgrade to SALE.
- **Cons of Variant B:** it blocks the main business case, the AUTH hold on a saved card at a scheduled time.
- **Decision:** Variant A, with the "inference, not direct quote" caveat carried into this ADR and the README warning. Neither variant has a code path that replaces AUTH with SALE.

### 3. A token argument on `Charge` and `HoldCharge` instead of new functions

- **Cons:** WayForPay's CHARGE contract needs exactly one of the card fields or `recToken`. A signature with two optional payables would let the both-empty and both-set call sites compile and defer the error to run time. Rejected in favour of dedicated functions, following ADR 0007.

## Decision

- `CardToken{RecToken}` validates the token (not blank, at most 255 characters, characters `A-Za-z0-9._:-` only) and contributes exactly `recToken` to the request. It prints masked: the first 6 and last 4 characters stay, and a token of 10 characters or fewer is masked entirely; `encoding/json` masks it too.
- `ChargeWithToken` (SALE) and `HoldChargeWithToken` (AUTH) take a `CardToken` and an optional service URL. The merge order (payable, signature, client, service URL) matters, because the signature is computed after the payable fields and before the client fields.
- The hold-timeout guard and injection of ADR 0007 apply to the token functions unchanged.
- The signer is unchanged: `recToken` is never signed, and `forCharge` appends card fields only when the request has a `card` key.
- `clientIpAddress` is sent only when the transaction has a `Client`, and `Client` has no IP field: the value is the IP of the current request (ADR 0014) or, with no request context (a queue or a command), `127.0.0.1`. The package cannot send an address captured earlier.

## Consequences

- The primary hold-on-saved-card scenario is deliverable without PCI scope for the application.
- One new type and two thin functions; no duplicated payload code.
- The package stores no tokens, revokes none and deduplicates no charges: idempotency by `OrderReference` and reconciliation with `CheckStatus` after a timeout are the application's job.
- The `payable` interface is unexported, so adding a payable later is a module-internal change.

### Negative / risks accepted

- **R-1 (unverified):** AUTH with `recToken` is inferred from the CHARGE parameter table, not confirmed by a direct WayForPay statement, and no sandbox run was made. Verify the combination against a WayForPay sandbox or test merchant account before production use.
- **R-2 (pinned, not explained):** the card path's signature fields do not match the fields of WayForPay's documented CHARGE signature. The fixtures pin the current signature and changing it risks breaking charges that work today. It does not affect the token path, because a token request has no `card` key, so its signature matches the documentation whatever the card path does.
- `clientIpAddress` is not sent from a queue or command with a real address: see the Decision above.
