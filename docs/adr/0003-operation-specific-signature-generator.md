# 3. One signature method per operation, in an unexported type

## Context

WayForPay authenticates requests with an HMAC-MD5 signature over an ordered list of fields, and the list differs for every operation: purchase signs the product arrays, refund signs four scalars, check status signs two. A different order gives a different hash and the API rejects the request.

## Alternatives Considered

### 1. One generic function with a field-order table

- **Cons:** the order lives in a lookup away from the call site; array fields (products) need special cases; a wrong order fails silently.

### 2. Signature code inside each operation

- **Cons:** mixes HTTP and business logic with cryptography; the signature cannot be tested without a request.

### 3. A `signer` type with one method per operation (chosen)

- **Pros:** each method is a readable specification of one operation's field order; each is testable alone.
- **Cons:** the method count grows with the API.

## Decision

`signer` (`signature.go`) holds the secret key and is unexported: signing is an implementation detail, and a public signer would invite callers to sign requests the package should build. It offers:

- `sign(fields ...any) string`, which joins the values with `;` and returns the lowercase hex HMAC-MD5.
- `verify(fields []any, signature string) bool`, which compares with `hmac.Equal` (constant time). A blank or whitespace-only key never verifies (ADR 0019).
- One `forX` method per operation (`forPurchase`, `forCharge`, `forRefund`, `forCheckStatus`, the MMS ones, and so on), each picking the fields from the request in the documented order.
- `forResponse(orderReference, status, time)` for the webhook acknowledgment.

A field that is missing from the request counts as an empty string in the signature. Values are converted to strings by the package's own conversion, which the signature fixtures pin.

## Consequences

- The field order of each operation is explicit and pinned by `testdata/fixtures/signatures.json` and the request fixtures.
- Fields that WayForPay does not sign (`merchantTransactionType`, `holdTimeout`, `recToken`) never reach the signer, so adding them to a request cannot change a signature (ADR 0007, ADR 0008).
- Duplicated field lists across methods are intentional: each operation has its own list in the WayForPay documentation.
- The joined string does not escape `;`, which is why the webhook rejects `;` in its signed fields (ADR 0019).
