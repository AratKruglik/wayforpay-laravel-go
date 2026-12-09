# 15. Responses that are not a JSON object

## Context

WayForPay answers with a JSON object. A proxy, an outage or a misrouted request can produce an HTML page, an empty body, invalid JSON, or valid JSON that is not an object (a list, a string, a number, `null`). None of these is a WayForPay refusal, and none has a `reasonCode` to read.

## Decision

`*UnexpectedResponseError` reports a 2xx response whose body is not a JSON object. Its message is `<prefix> response is not a JSON object`, where the prefix is `API` or `MMS API`. It is not an `*APIError`: `errors.As` with `*APIError` does not match it, so a caller that handles WayForPay refusals does not treat a broken proxy as one.

The response parser (`parseResponse`) follows these rules:

1. An HTTP status of 400 or above is an `*APIError` with the message `<prefix> request failed` and `Response{"status", "body"}`.
2. A body that is not a JSON object is an `*UnexpectedResponseError`.
3. `reasonCode`, when present, is read as an integer (`"1101"` and `1101.9` both read as `1101`). A documented code that is neither success nor pending is an `*APIError` carrying the code. Its message is the response's `reason` when that is a string, otherwise the code's own description.
4. A `reasonCode` that is missing, not numeric or not documented is **not** an error: the call is treated as successful and the body is returned. Callers check `transactionStatus` (README, "A response without an error is not a paid order").

The currency rates operation has its own parser (ADR 0010).

## Consequences

- An application can tell "WayForPay refused" (`*APIError`), "WayForPay answered with something unreadable" (`*UnexpectedResponseError`) and "WayForPay was not reached" (a wrapped transport error, ADR 0001).
- A JSON list, string or `null` body fails the same way as an HTML body.
- Unknown reason codes pass silently by design, so a code WayForPay introduces later does not break working integrations; the cost is the caveat above.
