# 10. Currency rates: result type and local response parsing

## Context

The `CURRENCY_RATES` response is unlike the other operations (wiki: <https://wiki.wayforpay.com/uk/view/1737715>):

1. Its keys are uppercase (`REASONCODE`, `REASON`, `RATESDATE`, `RATES`), while the shared response parser reads `reasonCode`. Fed this response, it would treat a failure as success.
2. A code the parser does not know, or no code at all, passes it unchecked.
3. The rates mix integers and floats (`26.45` and `192278` in one map).
4. `RATESDATE` can differ from the requested date: WayForPay returns the nearest available rates.

## Alternatives Considered

### 1. Teach the shared parser the uppercase keys

- **Cons:** couples a shared helper to one operation's casing, and every other operation would pay for the extra check.

### 2. Return the raw `map[string]any`

- **Cons:** leaks the uppercase keys and mixed number types to every caller.

### 3. A typed result built locally (chosen)

- **Pros:** callers get one uniform shape; the shared parser stays untouched.

## Decision

- `Rates{Date int64; ByCurrency map[string]float64}` is the result. `Rates.Validate` checks its invariants (`Date > 0`, every key is exactly three uppercase letters, every value is finite and non-negative).
- `CurrencyRates(ctx, orderDate, currency)` does not call the shared parser. It validates the input, builds and signs the payload, sends it, and parses the response locally in `parseRatesResponse` and `buildRates`. It reads `REASONCODE`/`REASON` first and falls back to `reasonCode`/`reason`. Normalization (uppercase keys, integer rates as floats, narrowing to the requested currency) happens before the result is validated.

| Case | Behaviour |
|---|---|
| `currency` requested but absent from `RATES` | empty map, no error |
| `RATES` absent or `null` | empty map |
| `RATES` present but not an object or a list of numbers | `*APIError` `Invalid RATES in currency rates response` |
| `RATESDATE` absent, non-numeric or <= 0 | `*APIError` |
| any reason code other than 1100, or none | `*APIError` |
| `currency` in any letter case | accepted, sent and narrowed in uppercase |
| `currency` not exactly three letters (a trailing newline makes it invalid) | `*ArgumentError`, nothing sent |
| non-positive `orderDate` | `*ArgumentError`, nothing sent |
| body that is not a JSON object | `*APIError` `Malformed currency rates response` |

- A response that `Rates.Validate` rejects becomes an `*APIError` with the message `Malformed currency rates response`, and its `Unwrap` returns the `*ArgumentError` that explains why.
- The signer's `forCurrencyRates` signs `[merchantAccount, orderDate]` only; the currency is never signed.
- WayForPay does not sign the response. Trust rests on TLS alone, unlike webhooks.

## Consequences

- The shared parser and every operation that uses it are untouched.
- Callers get one float map whatever WayForPay sent.
- The format of a non-1100 response is undocumented, so both key casings are read; neither has been checked against a live sandbox call.
- Caching is left to the application.
