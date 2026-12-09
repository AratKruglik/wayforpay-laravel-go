# 11. Go types instead of runtime type checks

## Context

Several inputs are lists or choices that a looser API would accept as untyped data and check at run time: the products of a `Transaction` or a `Settle` call, the payable of a charge, a status or reason code read from a response. A check at run time needs an error value, a message and a test for each way the input can be wrong.

## Decision

Where Go's type system can say it, the signature says it, and the package has no run-time check and no error for the wrong type:

```go
type Transaction struct{ Products []Product /* ... */ }

func Settle(ctx context.Context, orderReference string, amount float64, currency string, products []Product) (map[string]any, error)
```

A `[]Product` cannot hold anything but products, so "an item is not a product" cannot happen. The same holds for `Card` and `CardToken` as the two payables (ADR 0008), for `URLs` instead of two loose strings, and for `Form`'s `[]FormField` instead of a map of unknown order.

Enumerations are named types with documented constants and a parser that reports unknown values instead of inventing them: `ReasonCode` with `ParseReasonCode(int64) (ReasonCode, bool)`, `TransactionStatus` with `ParseTransactionStatus`, `PartnerStatus` with `ParsePartnerStatus` and `CompensationType` with `ParseCompensationType`. A value WayForPay adds later therefore reaches the caller as an unparsed string or number, not as a wrong constant.

Two kinds of invalid input remain representable and are checked: a `float64` can be `NaN` or infinite (ADR 0019), and a string can be empty, too long or malformed (ADR 0004).

The request fixture test builds every request fixture through this typed API and compares the sent request. A case such as a non-product in a product list cannot be written at all, so it has no fixture. The test asserts the exact number of fixtures it checked, so a new fixture cannot slip past it unnoticed.

## Consequences

- The wrong-type mistake becomes a compile error.
- Callers who build products from untyped data (JSON, a form) convert each item to `Product`, and `Product.Validate` still checks name, price and count.
- Fewer error paths to document and test.
