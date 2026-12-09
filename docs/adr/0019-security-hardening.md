# 19. Security hardening beyond the wire protocol

## Context

The WayForPay protocol signs `;`-joined fields without escaping, accepts HMAC with whatever key the merchant configured, and returns numbers as the caller supplied them. A package that follows it literally has four weaknesses that a review of the package found. Each is closed in code from the first release, and each is stated in the README. The identifiers (SEC-01, SEC-04, SEC-11, NEW-2, NEW-3) are the finding numbers of the package's security review.

## Decision

**SEC-01: a blank secret key rejects every webhook.** With a blank or whitespace-only `WAYFORPAY_SECRET_KEY`, anyone can compute a valid signature. `signer.verify` returns false for such a key, so `HandleWebhook` answers `ErrSignatureMismatch` (403) and dispatches no event. Outgoing requests are still signed with the configured key, so a mistake in configuration shows up as WayForPay rejecting the request rather than as a silently insecure webhook.

**SEC-11: a signed field that contains `;` is rejected.** The signed string of a webhook joins eight fields with `;` and does not escape it. A purchase form's signature covers `merchantAccount;merchantDomainName;orderReference;orderDate;amount;currency;<products>...`, and that signature is visible to the payer. If a product name or an order reference of the form contains `;`, the field boundaries shift: a payload whose `merchantAccount` is the first segments of the form's signed string and whose remaining fields complete it verifies as an `Approved` webhook for another order. WayForPay never puts `;` in the other seven fields. `HandleWebhook` therefore answers `ErrSignatureMismatch` when any signed field except `orderReference` contains `;`, before it verifies the signature. `orderReference` is exempt because a merchant may use `;` in its own references; with the other seven fields free of `;`, the shifted segments cannot be made to form a valid status. The same signing rule applies to the card-verification form.

Changing the signed string itself was rejected: it would break the protocol and the request fixtures. The check lives at the webhook boundary because `verify` does not know which field is the order reference.

**Non-finite amounts.** `NaN` and `±Inf` compare false against every bound and would reach a signature as `"NAN"` or `"INF"`. `Transaction.Amount`, `Transaction.RegularAmount`, `Product.Price`, `AccountTransfer.Amount` and the amount arguments of `Refund`, `CancelHold`, `Settle` and `P2PCredit` are checked for finiteness and fail with an `*ArgumentError`.

**Masking.** `Card`, `CardToken`, `CompensationCard`, `CompensationAccount`, `AccountTransfer`, `Partner`, `Merchant`, `PartnerUpdate` and `Config` implement `fmt.Formatter` and `slog.LogValuer`, so `%v`, `%+v`, `%#v` and structured logs show masked values, and the sensitive fields are tagged `json:"-"` (`CardToken` masks itself in `MarshalJSON`). The masked values are the card number's last four digits, a CVV as `***`, a token's first six and last four characters, an IBAN's first and last four characters, and `********` for the secret key. An IBAN of eight characters or fewer and an OKPO of two or fewer are masked entirely. `Partner`, `Merchant` and `PartnerUpdate` mask `CompensationCardToken` because it is a card credential even though it is a token. `%#v` prints the masked view type (`wayforpay.maskedCard{...}`), which is the price of masking through a view type. Request bodies carry the real values.

**Not enforced, documented.** The package cannot know the application's orders, so two checks stay with the application and are written in the README: look the order up by exact `orderReference` and compare `amount`, `currency` and `merchantAccount` with it in the listener (SEC-04), and treat an unknown `reasonCode` as success only if `transactionStatus` agrees (NEW-2). A webhook is acknowledged even when no listener is registered (NEW-3).

## Consequences

- A forged `Approved` webhook cannot be built from a payment form's signature.
- A deployment with a missing key refuses webhooks instead of accepting forged ones.
- Logging a request value or the `*Package` cannot leak a card number, CVV, token, account number, IBAN, OKPO or the secret key.
- An array or object in a signed webhook field gets 400 before the signature is checked, so an unsigned request cannot cause a 500 or an error report.
- An application that signs its own test webhooks with an empty key gets 403 and has to use a real test key.
- The `;` check refuses a webhook that WayForPay never sends, so it costs no legitimate traffic.
