# 9. `/verify` is a browser form-POST endpoint

## Context

`https://secure.wayforpay.com/verify` renders a browser-side card lookup wizard (`lookupCard`), like `/pay`. A server-side POST of JSON to it gets the wizard's HTML page, not a `url` or a token. The `returnUrl` (where the browser goes afterwards) and `serviceUrl` (where `recToken` is delivered by webhook) belong to a form the cardholder's browser submits. Source: <https://wiki.wayforpay.com/en/view/852189>.

A second force: a webhook's JSON body can arrive without a JSON `Content-Type`. A framework that parses form input before the handler runs corrupts such a body, because form parsing rewrites `.` and spaces in field names.

## Alternatives Considered

### 1. A server-to-server `Verify` that returns the token

- **Cons:** WayForPay has no such endpoint; the token is only delivered by webhook.

### 2. Redact `recToken` and card data from `APIError.Response` of a failed token lookup

- **Rejected.** The reason-code branch of the response parser already attaches the full body, and a redacting branch would make the two inconsistent. The known exposure of `recToken` in `APIError.Response` stays open.

## Decision

- `VerifyFormData(ctx, orderReference, urls, currency)` builds and signs the payload (`merchantAccount`, `merchantDomainName`, `apiVersion`, `orderReference`, `amount = 0`, `currency`, `paymentSystem = lookupCard`, `returnUrl`, optional `serviceUrl`, `merchantSignature`). `Verify` renders it with the same auto-submit form as `Purchase`, posting to the verify URL. An empty currency means `UAH`. The order reference and currency are validated like a `Transaction`'s, and the URLs like the purchase URLs. `urls.Return` is always required; `urls.Service` is validated only when set (ADR 0018).
- `HandleWebhookRequest(r)` reads the raw request body and decodes it by content type, with fallbacks (a JSON body sent as a form, a form whose only field name is the JSON body). `HandleWebhook(ctx, data)` stays for callers that already hold the decoded payload.
- The signer's `forVerify` signs five named keys.

## Consequences

- `Verify` and `VerifyFormData` follow the pattern of `Purchase` and `Hold`.
- A webhook with a decimal `amount` decodes correctly whatever the `Content-Type` header says.
- The shape of the webhook handler (raw request in, input middleware bypassed) is a consequence of this decision and of ADR 0016.
