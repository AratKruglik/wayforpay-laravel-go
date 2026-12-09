# 18. The zero value means "not set"

## Context

WayForPay requests have many optional fields: a `Transaction`'s order timeout, regular payment settings and payment systems, a `Client`'s address, the return and service URLs, a partner's compensation method, the `rec2Token` of a P2P credit. Go has no default or named arguments, and a string or number field cannot be absent.

## Alternatives Considered

### 1. Pointers for every optional field

- **Cons:** `&"x"` is awkward for strings and numbers, every reader has to nil-check, and literals become noisy.

### 2. Functional options or a builder

- **Cons:** extra types and ceremony for a data record, and options hide which fields exist from godoc.

### 3. The zero value means "not set" (chosen)

- **Pros:** a struct literal names only what it sets; the zero `URLs{}` is a valid "no URLs".
- **Cons:** a legitimate zero cannot be sent.

## Decision

An empty string, a zero number or a nil pointer in an optional field is left out of the request. It applies to:

- the optional fields of `Transaction` (`PaymentSystems`, `DefaultPaymentSystem`, `OrderTimeout`, `OrderLifetime`, `RegularMode`, `RegularOn`, `DateNext`, `DateEnd`, `RegularCount`, `RegularAmount`, `HoldTimeout`) and of `Client`, `Partner`, `Merchant` and `AccountTransfer`;
- `URLs{Return, Service}`, where `Purchase` and `Hold` also treat `"0"` as not set, and the `serviceURL` argument of `CreateInvoice` and the charge functions likewise (not validated);
- `Verify`: `Return` is required, as the verification form needs it, and `Service` is validated only when set;
- the `currency` argument of `Verify` (`UAH`) and `CurrencyRates` (all currencies), the `comment` of `CancelHold` (`Hold cancelled`), the `products` of `Settle`, and the `toDate` of `MerchantBalance`;
- `rec2Token` of `P2PCredit`, where an empty value is sent as JSON `null`, because the signature includes the field;
- `CreateInvoice`, which takes a service URL and no return URL.

`PartnerUpdate` holds one field per updatable partner field. The fields are sent in the order the struct declares them, because a struct has no caller-defined order.

A negative number is still rejected with the field's usual message. An **explicit zero** is the one case that changes: `OrderTimeout`, `OrderLifetime`, `RegularCount`, `RegularAmount` and `HoldTimeout` of `0` are omitted rather than rejected, because they cannot be told from "not set".

## Consequences

- Code that builds a request reads as a list of the fields it actually sets.
- An explicit zero in those five fields is silently dropped, which the README states.
- An explicit empty `serviceUrl` for `Verify` cannot be told apart from no `serviceUrl`, so it is never validated.
- The order of an update's fields is fixed; a fixture that sends the same update in another order is compared after decoding.
