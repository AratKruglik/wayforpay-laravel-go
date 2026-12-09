# 7. Two-phase holds via dedicated `Hold*` functions

## Context

A hold (AUTH) freezes funds on a card without capturing them. A later SETTLE captures some or all of the frozen amount; a REFUND releases it. The widget path (`Purchase`, `PurchaseFormData`) sends no `merchantTransactionType`, and `Charge` always sends `SALE`. A hold needs `merchantTransactionType=AUTH` and a `holdTimeout`.

Neither field is signed, so adding them touches no signer method. `Package.transactionFields` is shared by `Purchase`, `PurchaseFormData`, `CreateInvoice` and every charge, so a hold-only field has to be introduced without leaking into the other operations.

## Alternatives Considered

### 1. A mode argument on `Purchase` and `Charge`

- **Cons:** every caller passes a mode they never use, and the guard against a stray `holdTimeout` is harder to reason about. Dedicated functions make the intent visible at the call site.

### 2. Register the in-flight reason codes 5100, 5105 and 1131 without an `IsPending` predicate

- **Cons:** the response parser treats a code outside the documented set as no error. Registering the codes without the predicate would turn these legitimate in-flight codes into errors.

### 3. Make the guard read the resolved hold timeout

- **Cons:** the resolved value also falls back to `WAYFORPAY_HOLD_TIMEOUT`. A guard on it would reject every plain purchase as soon as the environment variable is set.

## Decision

- New functions: `Hold`, `HoldFormData`, `HoldCharge` and `CancelHold`, the last one `Refund` with the default comment `"Hold cancelled"`.
- `transactionFields(tx, hold)` is the single place where `holdTimeout` is injected (`hold == true`) and guarded (`hold == false`):

  ```go
  if !hold {
      if tx.HoldTimeout != 0 {
          return nil, &ArgumentError{Message: holdTimeoutNotAllowedMessage}
      }
      return data, nil
  }
  timeout := cmp.Or(tx.HoldTimeout, p.cfg.DefaultHoldTimeout)
  ```

  The guard reads the transaction's own field, never the resolved value (Alternative 3).
- `merchantTransactionType=AUTH` is added after the signature is generated, because it is not signed.
- `ReasonCode` gains `ReasonTransactionInProcessing` (1131), `ReasonWait3DSData` (5100) and `ReasonWaitingAmountConfirm` (5105) with `IsPending`, and the response parser skips both successful and pending codes.
- `Settle(ctx, orderReference, amount, currency, products)` sends `productName`, `productPrice` and `productCount` when `products` is not empty. The package does not check that the products add up to `amount`, or that `amount` is within the AUTH amount: it keeps no state about the hold, and WayForPay rejects a mismatch with a non-success reason code.
- The resolved hold timeout must be between 60 and 1728000 seconds, whether it comes from the transaction or from `WAYFORPAY_HOLD_TIMEOUT`; otherwise the call fails with an `*ArgumentError` at call time, not at startup. A timeout of zero means "not set" (ADR 0018).

## Consequences

- Hold creation and finalization are explicit and discoverable: `Hold`, `HoldFormData`, `HoldCharge`, `Settle`, `CancelHold`.
- The guard and the injection live in one function, so they cannot disagree.
- The signer is unchanged for holds.
- Accepted risks: the widget path's default `orderTimeout` window (49000 seconds unless the transaction sets one) may interact with a long `holdTimeout`; WayForPay does not document one specific synchronous `transactionStatus` after a hold, so use `TransactionStatus.IsHold`; `CancelHold` on a settled transaction performs a real refund.
