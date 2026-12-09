# 2. `Purchase` returns an HTML form, not a URL

## Context

WayForPay's hosted payment page (`https://secure.wayforpay.com/pay`) accepts the signed payment fields as a form POST. A redirect URL with a query string does not work, so a function that starts a browser-side payment cannot return a link.

## Alternatives Considered

### 1. Return a redirect URL with query parameters

- **Cons:** the hosted page requires POST, not GET.

### 2. Return only the form fields

- **Pros:** the application controls the markup.
- **Cons:** every caller has to build and auto-submit the form. This stays available as `PurchaseFormData`.

### 3. Return a self-submitting HTML page (chosen)

- **Pros:** the string is a complete response body; the browser submits it without help.
- **Cons:** the structure of the page is fixed.

## Decision

`Purchase` returns the complete self-submitting HTML document as a `string`. `PurchaseFormData` returns the same fields as a `Form`. `Hold`/`HoldFormData` (ADR 0007) and `Verify`/`VerifyFormData` (ADR 0009) follow the same pairing.

```go
html, err := wayforpay.Purchase(ctx, tx, wayforpay.URLs{Return: returnURL, Service: serviceURL})
form, err := wayforpay.PurchaseFormData(ctx, tx, wayforpay.URLs{})
```

`Form` is `[]FormField{Name string; Value any}`, not a map: WayForPay's signature and the form's input order depend on field order, and Go maps do not keep it. `Form.MarshalJSON` writes a JSON object in field order, so an SPA gets the fields in the order they were built. `Value` is a `string`, an `int64`, a `float64` or, for the product lists, a `[]any` of those; the product lists render as `name[]` inputs.

Every value is escaped with an HTML escaper that matches the fixtures byte for byte (the fixtures include Cyrillic text and quotes). Text that is not valid UTF-8 is replaced with U+FFFD, one per run of bad bytes.

The functions that only build a form do no I/O; they still take a `ctx`, because they read the configuration from the application it carries.

## Consequences

- `Purchase`'s result is a complete response body for a redirect page.
- All values are escaped, so product names with quotes or markup cannot break out of the form.
- `Purchase` returns a string where most operations return a `map[string]any`.
