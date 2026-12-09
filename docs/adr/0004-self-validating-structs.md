# 4. Plain structs that validate themselves

## Context

Payment objects (transactions, products, clients, cards) become fields of a request to an external API, so an invalid value has to fail before the request leaves the process. Go has no constructors, no readonly fields and no named arguments, so the usual ways to get an always-valid object are different from other languages'.

## Alternatives Considered

### 1. Unexported fields behind a validating constructor

- **Pros:** an existing value is always valid.
- **Cons:** long positional argument lists or a second options type for every request type; values cannot be built as literals, decoded from JSON, or compared in tests; the zero value is unusable.

### 2. A builder with a final `Build()`

- **Cons:** more code and mutable state between construction and `Build()`.

### 3. Functional options

- **Cons:** the same ceremony as a builder, and options hide which fields exist from godoc.

### 4. Exported fields and a `Validate() error` method (chosen)

- **Pros:** a struct literal is the constructor, so named fields give the readability of named arguments; the zero value means "not set" (ADR 0018); one method documents every rule.
- **Cons:** an invalid value can exist; a caller can forget to validate.

## Decision

Every request type is a struct with exported fields and a `Validate() error` that reports the first invalid field as an `*ArgumentError` with a fixed English message, such as `Amount must be greater than 0`. Every operation calls `Validate` on the request types it takes before it builds a request, so the check cannot be forgotten; a caller may call it earlier to fail sooner. `Transaction.Validate` also validates its `Products` and `Client`, and `Partner.Validate` and `Merchant.Validate` validate their compensation card and account.

| Type | Validations |
|------|-------------|
| `Transaction` | order reference non-blank and at most 64 characters; amount finite and > 0; currency one of UAH, USD, EUR, PLN, GBP; order date > 0; optional numbers not negative; `HoldTimeout` between 60 and 1728000 |
| `Product` | name non-blank and at most 255 characters; price finite and >= 0; count >= 1 |
| `Client` | email, phone, country and name length rules, each only when set |
| `Card` | number 13 to 19 digits with a Luhn check; month 01 to 12; two-digit year; CVV of 3 or 4 digits; holder length |
| `CardToken` | non-blank, at most 255 characters, characters `A-Za-z0-9._:-` only |
| `AccountTransfer` | UAH only; IBAN format and checksum; OKPO digits |

The message texts are part of the contract: they are shown to people and pinned by the fixtures. That is why staticcheck's ST1005 (capitalised error strings) is disabled in `staticcheck.conf`.

Types that carry card data, tokens, IBANs or the secret key print masked (ADR 0019).

## Consequences

- Code that builds a request value reads like named arguments, and tests build one as a literal.
- Validation is stricter than the gateway in places (a Luhn check on cards), which stops obvious mistakes before they cost a request.
- A request value that was valid when built can be changed afterwards; the operation re-validates it on every call.
