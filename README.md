# wayforpay-laravel-go

WayForPay payment gateway integration for Laravel for Go (`go.laravel.com`). Forked from [aratkruglik/wayforpay-laravel](https://github.com/AratKruglik/wayforpay-laravel).

It sends purchase, hold, charge, refund, recurring, P2P and marketplace (MMS) requests through the framework's HTTP client with no external SDK, signs them with HMAC_MD5, renders the payment forms and verifies webhooks. Request types are plain structs that validate themselves before a request leaves the process.

Requires Go 1.27 and `go.laravel.com` v0.3.0. Every function takes a `context.Context` first, because it does I/O or reads the application's configuration from it.

## Table of Contents

- [Installation](#installation)
- [Configuration](#configuration)
- [Conventions](#conventions)
- [Usage](#usage)
  - [Purchase (Widget)](#1-purchase-widget)
  - [Invoices](#2-invoices)
  - [Direct Charge (Host-to-Host)](#3-direct-charge-host-to-host)
  - [Recurring Payments](#4-recurring-payments)
  - [Refunds](#5-refunds)
  - [Holds (Two-Phase Payments)](#6-holds-two-phase-payments)
  - [Token-Based Charging (Merchant-Initiated)](#7-token-based-charging-merchant-initiated)
  - [P2P Credit (Payouts)](#8-p2p-credit-payouts)
  - [P2P Account Transfer](#9-p2p-account-transfer)
  - [Card Verification](#10-card-verification)
  - [Check Status](#11-check-status)
  - [Currency Rates](#12-currency-rates)
- [Errors](#errors)
- [Webhooks](#webhooks)
- [Marketplace Integration (MMS API)](#marketplace-integration-mms-api)
- [Sensitive data](#sensitive-data)
- [Testing](#testing)
- [Behaviour you should know](#behaviour-you-should-know)
- [Verification](#verification)
- [Architecture decisions](#architecture-decisions)
- [License](#license)

---

## Installation

```bash
go get github.com/AratKruglik/wayforpay-laravel-go
```

List the package in the application's options, usually `bootstrap/app.go`:

```go
package bootstrap

import (
	laravel "go.laravel.com"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{wayforpay.New()},
		// ...
	}
}
```

The package reads its configuration from the environment, registers itself as a service and adds the `CaptureClientIP` middleware to the `web` and `api` groups (see [Behaviour you should know](#behaviour-you-should-know)). Registering it twice on the same value gives the same configuration and one middleware each.

A function called with a context that does not belong to an application with this package listed panics with a message that says to add `wayforpay.New()` to `laravel.Options.Packages`. That is a programming error, not a runtime condition.

## Configuration

There is no config file and no install command. The package reads these variables; add them to your `.env.example`, and your credentials to `.env`:

```env
WAYFORPAY_MERCHANT_ACCOUNT=your_merchant_login
WAYFORPAY_SECRET_KEY=your_secret_key
WAYFORPAY_MERCHANT_DOMAIN=your_domain.com
WAYFORPAY_TIMEOUT=30
WAYFORPAY_HOLD_TIMEOUT=1728000
```

| Variable | Default | Meaning |
|---|---|---|
| `WAYFORPAY_MERCHANT_ACCOUNT` | empty | Merchant login |
| `WAYFORPAY_SECRET_KEY` | empty | Secret key for signatures and the recurring API. A blank or whitespace-only key rejects every webhook |
| `WAYFORPAY_MERCHANT_DOMAIN` | empty | Merchant domain name |
| `WAYFORPAY_TIMEOUT` | `30` | HTTP timeout in whole seconds. A value that is not a positive whole number stops the application at startup |
| `WAYFORPAY_HOLD_TIMEOUT` | unset | Default hold timeout in seconds for `Hold`, `HoldCharge` and `HoldChargeWithToken`, used when the transaction has none. A value that is not a positive whole number stops the application at startup |

Credentials are read without being required, so a missing key is noticed at the first call, not at startup. A hold timeout outside 60..1728000 (`wayforpay.HoldTimeoutMin`, `wayforpay.HoldTimeoutMax`), from the variable or from the transaction, is an `*ArgumentError` when the hold is created.

To set a value in code instead, pass functions to `New`. They run after the environment is read:

```go
wayforpay.New(func(cfg *wayforpay.Config) {
	cfg.Timeout = 10 * time.Second
})
```

`Config` hides its `SecretKey` from `fmt`, `slog` and `encoding/json`.

## Conventions

- Every operation returns `(result, error)`. API operations return the decoded response as `map[string]any`; forms return `string` (HTML) or `Form`; `CurrencyRates` returns `Rates`.
- A zero value means "not set": an empty string, a zero number or a nil pointer is left out of the request. This applies to optional `Transaction` fields, `URLs`, `Client`, `Partner`, `Merchant`, `PartnerUpdate`, the `serviceURL` arguments and `rec2Token`. As a consequence an explicit `0` cannot be told from "not set" and is omitted instead of rejected; negative numbers are still rejected.
- Numbers in a decoded response are `int64` for whole numbers and `float64` otherwise.
- Validation errors are `*ArgumentError` with a fixed English message, such as `Amount must be greater than 0`. Every request type has a `Validate() error`, and every operation calls it for the request types it takes, so calling it yourself is optional.

---

## Usage

Each example assumes `ctx` is the context of a handler (`r.Context()`), a job, a listener or a command.

### 1. Purchase (Widget)

`Purchase` returns a self-submitting HTML page that sends the user to the WayForPay checkout page.

> **Warning:** WayForPay sends the cardholder's browser back to `Return` with an HTTP **POST**, not a GET. The route that handles it must accept POST and be exempt from CSRF verification, because the request comes from WayForPay's page, not from yours; otherwise the browser gets `405 Method Not Allowed` or a CSRF rejection. In `bootstrap/app.go`, add the path to `middleware.ValidateCSRFToken{Except: ...}`. This applies to every `Return` URL used with `Purchase`, `Hold` and `Verify`.

```go
html, err := wayforpay.Purchase(ctx, wayforpay.Transaction{
	OrderReference: "ORDER_1415379863",
	Amount:         100.50,
	Currency:       "UAH",
	OrderDate:      1415379863,
	Products:       []wayforpay.Product{{Name: "T-Shirt", Price: 100.50, Count: 1}},
	Client: &wayforpay.Client{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
		Phone:     "+380501234567",
	},
	PaymentSystems: "card;googlePay;applePay",
}, wayforpay.URLs{
	Return:  "https://myshop.com/payment/success",
	Service: "https://myshop.com/api/wayforpay/callback",
})
if err != nil {
	return err
}
```

Write `html` as the response body with `Content-Type: text/html`. A `Transaction` needs at least one product when a request is built; otherwise the call fails with an `*ArgumentError`. `OrderDate` is a Unix timestamp. Accepted currencies are UAH, USD, EUR, PLN and GBP.

#### Custom form rendering

For an SPA or a custom front end, `PurchaseFormData` returns the signed form fields in the order WayForPay receives them:

```go
form, err := wayforpay.PurchaseFormData(ctx, tx, urls)
if err != nil {
	return err
}

body, err := json.Marshal(map[string]any{
	"form_action": "https://secure.wayforpay.com/pay",
	"form_data":   form,
})
```

`Form` is a slice of `FormField{Name, Value}` whose `MarshalJSON` writes a JSON object in field order. Submit it as a POST form from the browser, one hidden input per field; for array values (`productName`, `productPrice`, `productCount`) repeat the input as `name[]`.

### 2. Invoices

Create a payment link to send by email or messenger:

```go
res, err := wayforpay.CreateInvoice(ctx, tx, "https://myshop.com/api/wayforpay/callback")
invoiceURL, _ := res["invoiceUrl"].(string)

_, err = wayforpay.RemoveInvoice(ctx, "ORDER_123")
```

The last argument is the service URL; `""` and `"0"` are not sent, and the value is not validated.

### 3. Direct Charge (Host-to-Host)

> **Warning:** Handling raw card data on your server puts it in PCI DSS scope.

For the AUTH (hold) variant, see [Creating a hold host-to-host](#creating-a-hold-host-to-host).

```go
card := wayforpay.Card{
	Number:   "4111111111111111",
	ExpMonth: "12",
	ExpYear:  "25",
	CVV:      "123",
	Holder:   "JOHN DOE",
}

res, err := wayforpay.Charge(ctx, tx, card, "")
if err != nil {
	return err
}
```

Do not read the absence of an error as success: see [the reason code caveat](#a-response-without-an-error-is-not-a-paid-order) and check `transactionStatus`.

The client IP sent with a charge is the request's IP; see [Behaviour you should know](#behaviour-you-should-know).

### 4. Recurring Payments

Create a subscription by setting the regular payment fields on the initial purchase:

```go
tx := wayforpay.Transaction{
	OrderReference: "SUB_123",
	Amount:         100.00,
	Currency:       "UAH",
	OrderDate:      1415379863,
	Products:       []wayforpay.Product{{Name: "Subscription", Price: 100.00, Count: 1}},
	RegularMode:    "monthly",
	RegularAmount:  100.00,
	DateNext:       "25.05.2025",
	DateEnd:        "25.05.2026",
}
```

Manage existing subscriptions. These calls authenticate with the secret key as `merchantPassword` on the regular payments API:

```go
_, err := wayforpay.SuspendRecurring(ctx, "SUB_123")
_, err = wayforpay.ResumeRecurring(ctx, "SUB_123")
_, err = wayforpay.RemoveRecurring(ctx, "SUB_123")
```

### 5. Refunds

```go
_, err := wayforpay.Refund(ctx, "ORDER_123", 50.00, "UAH", "Customer return")
```

### 6. Holds (Two-Phase Payments)

A hold (AUTH) freezes funds on the customer's card without capturing them. You create the hold first, then either **settle** it (capture some or all of the frozen amount) or **cancel** it (release the funds). Typical uses are bookings that need confirmation before charging, rental deposits, and flows where the final amount is known only after the AUTH step. See the [WayForPay wiki](https://wiki.wayforpay.com/view/852113) for the API contract.

`HoldTimeout` controls how long WayForPay keeps the hold active:

| | Value |
|---|---|
| Unit | seconds |
| Default | `WAYFORPAY_HOLD_TIMEOUT`, else WayForPay's own (20 days) |
| Minimum | `60` (`wayforpay.HoldTimeoutMin`) |
| Maximum | `1728000` (`wayforpay.HoldTimeoutMax`) |

```go
tx := wayforpay.Transaction{
	OrderReference: "HOLD_1415379863",
	Amount:         100.50,
	Currency:       "UAH",
	OrderDate:      1415379863,
	Products:       []wayforpay.Product{{Name: "Booking deposit", Price: 100.50, Count: 1}},
	HoldTimeout:    7 * 86400,
}
```

> **Warning:** 3DS is not supported for holds. If `merchantTransactionSecureType=3DS` is used, WayForPay returns `InProcessing` with `reasonCode` 5100 and requires a `COMPLETE_3DS` follow-up call that this package does not implement. `HoldCharge` always runs in `AUTO` mode. Check `ReasonCode.IsPending` on the response before treating it as final.

> **Warning:** Without a `Settle` call, WayForPay auto-cancels the hold within up to 21 calendar days. `HoldTimeout` caps at 20 days (1728000 seconds) and cannot extend the window past that.

> **Warning:** Holds are **incompatible** with installment payment systems (`payParts`, `payPartsMono`, `payPartsPrivat`, ...). For those, the bank pays the merchant immediately and collects from the buyer in instalments, so there is nothing to freeze. Use `Purchase` and `Refund` instead.

> **Warning:** On the widget path, `merchantTransactionType` and `holdTimeout` are **not** part of the HMAC signature, so a determined client can change them in the browser before submitting the form. Never base fulfilment (shipping goods, granting access) on the synchronous response or on the assumption that the submitted values were honoured. Rely on the `transactionStatus` of the signed webhook or `CheckStatus`.

A transaction that carries `HoldTimeout` is rejected with an `*ArgumentError` by `Purchase`, `PurchaseFormData`, `Charge`, `CreateInvoice` and `ChargeWithToken`.

#### Creating a hold via widget

```go
html, err := wayforpay.Hold(ctx, tx, wayforpay.URLs{
	Return:  "https://myshop.com/payment/success",
	Service: "https://myshop.com/api/wayforpay/callback",
})
```

The form sends `merchantTransactionType=AUTH` and `holdTimeout` in addition to the purchase fields. For custom rendering use `HoldFormData` the same way as `PurchaseFormData`.

#### Creating a hold host-to-host

> **Warning:** Handling raw card data on your server puts it in PCI DSS scope.

```go
res, err := wayforpay.HoldCharge(ctx, tx, card, "")
if err != nil {
	return err
}

if raw, ok := res["reasonCode"].(int64); ok {
	if code, known := wayforpay.ParseReasonCode(raw); known {
		switch {
		case code.IsPending():
			// AUTH is still in progress (ReasonWait3DSData, ReasonTransactionInProcessing): not final yet
		case code.IsSuccess():
			// AUTH accepted synchronously: the hold is in place
		}
	}
}
```

Neither branch replaces the webhook: confirm the final state through the signed webhook or `CheckStatus`.

#### Settling a hold

Capture the full authorized amount:

```go
_, err := wayforpay.Settle(ctx, "HOLD_123", 100.50, "UAH", nil)
```

Capture a partial amount; the remainder is released to the customer:

```go
_, err := wayforpay.Settle(ctx, "HOLD_123", 60.00, "UAH", nil)
```

Attach line items:

```go
_, err := wayforpay.Settle(ctx, "HOLD_123", 60.00, "UAH", []wayforpay.Product{
	{Name: "Booking deposit", Price: 60.00, Count: 1},
})
```

The package does **not** check that the sum of `Price * Count` equals `amount`, or that `amount` is within the original AUTH amount. WayForPay checks both and rejects a mismatch with a non-success `reasonCode`, which surfaces as an `*APIError`.

#### Cancelling a hold

> **Warning:** `CancelHold` is not a safe no-op. On an already settled transaction it performs a **real refund** of captured funds, because it is the same `REFUND` operation. Verify that the transaction is still held (`CheckStatus` and `TransactionStatus.IsHold`) before calling it.

```go
_, err := wayforpay.CancelHold(ctx, "HOLD_123", 100.50, "UAH", "")
_, err = wayforpay.CancelHold(ctx, "HOLD_123", 100.50, "UAH", "Duplicate order")
```

An empty comment sends `"Hold cancelled"`.

#### Hold statuses and lifecycle

| Status | Meaning |
|---|---|
| `StatusWaitingAuthComplete` | Hold created, awaiting settle or cancellation |
| `StatusWaitingConfirm` | Awaiting amount confirmation (also used outside holds) |
| `StatusApproved` | Settled (captured) or otherwise completed |
| `StatusExpired` | Auto-cancelled without a `Settle` call |
| `StatusRefunded` | Cancelled with `CancelHold` or `Refund` |

```go
func TrackHolds(ctx context.Context, e wayforpay.CallbackReceived) error {
	status, _ := e.Data["transactionStatus"].(string)
	if s, ok := wayforpay.ParseTransactionStatus(status); ok && s.IsHold() {
		// The hold is still open: neither settled nor cancelled
	}
	return nil
}
```

The synchronous `transactionStatus` right after creating a hold is not guaranteed by WayForPay's documentation to be one specific value; use `IsHold` instead of matching a single status.

### 7. Token-Based Charging (Merchant-Initiated)

Charge or hold a previously saved card through WayForPay's `recToken`, **without the cardholder present**, at any moment your application chooses, for example exactly 24 hours before a booked event. This differs from `RegularMode` subscriptions (§4), where WayForPay owns the schedule.

> **Warning:** WayForPay's public documentation does not explicitly say that `merchantTransactionType=AUTH` may be combined with `recToken`. Support for `HoldChargeWithToken` is inferred from the CHARGE parameter table (see [ADR 0008](docs/adr/0008-token-based-charging.md)), not from confirmation of this combination. **Verify it against a WayForPay sandbox or test merchant account before relying on it in production.**

Unlike [Direct Charge](#3-direct-charge-host-to-host) and [Creating a hold host-to-host](#creating-a-hold-host-to-host), token-based charging does **not** require PCI DSS compliance: the card number never passes through your application. The cardholder's consent to future charges must be obtained by your application when the token is created (during `RegularMode` setup or `Verify`); the package neither tracks nor enforces it.

```go
token := wayforpay.CardToken{RecToken: savedRecToken}

// SALE: immediate withdrawal
res, err := wayforpay.ChargeWithToken(ctx, tx, token, "")

// AUTH: hold funds, to be settled later with Settle
res, err = wayforpay.HoldChargeWithToken(ctx, holdTx, token, "")
_, err = wayforpay.Settle(ctx, holdTx.OrderReference, 100.50, "UAH", nil)
```

**Note:** token charges often run from a queue worker or a scheduled task, where no request is being handled. `clientIpAddress` is sent only when the transaction carries a `Client`; with no request context it is `127.0.0.1`. To send a meaningful address for WayForPay's fraud scoring, attach a `Client` and charge from a request, or accept the fallback.

**Note:** use a unique `OrderReference` for every charge attempt, and prefer `CheckStatus` over blindly retrying after a network timeout: WayForPay may have accepted the charge even though your process never saw the response.

`recToken` comes from a `RegularMode` transaction or from `Verify` and arrives unchanged in the `CallbackReceived` event (see [Webhooks](#webhooks)). The package does not store tokens.

### 8. P2P Credit (Payouts)

Send funds from the merchant account to a recipient card:

```go
_, err := wayforpay.P2PCredit(ctx, "PAYOUT_001", 500.00, "UAH", "4111111111111111", "")
```

The last argument is the optional `rec2Token`; an empty one is sent as JSON `null`.

### 9. P2P Account Transfer

Transfer funds to a bank account (UAH only):

```go
res, err := wayforpay.P2PAccount(ctx, wayforpay.AccountTransfer{
	OrderReference: "TRANSFER_001",
	Amount:         1500.00,
	Currency:       "UAH",
	IBAN:           "UA213223130000026007233566001",
	OKPO:           "12345678",
	AccountName:    "FOP Ivanov I.I.",
	Description:    "Payout for services",
	ServiceURL:     "https://myshop.com/api/wayforpay/callback",
	RecipientEmail: "recipient@example.com",
})
```

### 10. Card Verification

Verify a card by rendering an auto-submitting HTML form that opens WayForPay's `lookupCard` wizard in the cardholder's browser. No amount is charged or blocked.

> **Warning:** `Verify` returns an HTML form, not a URL, like [`Purchase`](#1-purchase-widget). WayForPay POSTs the browser back to `Return` after the wizard and delivers `recToken` to `Service` by webhook, not in an HTTP response. There is no server-to-server way to call `/verify` and receive a token.

```go
html, err := wayforpay.Verify(ctx, "VERIFY_ORDER_001", wayforpay.URLs{
	Return:  "https://myshop.com/verify/return",
	Service: "https://myshop.com/api/wayforpay/callback",
}, "")
```

The last argument is the currency; `""` means `UAH`. `Return` is required; `Service` is validated only when it is not empty. Use `VerifyFormData` for custom rendering, the way `PurchaseFormData` works for [purchase forms](#custom-form-rendering). `recToken` arrives through the webhook and can be used with [`ChargeWithToken` and `HoldChargeWithToken`](#7-token-based-charging-merchant-initiated).

### 11. Check Status

```go
res, err := wayforpay.CheckStatus(ctx, "ORDER_123")
status, _ := res["transactionStatus"].(string)
```

### 12. Currency Rates

Fetch WayForPay's exchange rates for a date, optionally narrowed to one currency:

```go
rates, err := wayforpay.CurrencyRates(ctx, 1519885604, "")
usd := rates.ByCurrency["USD"]

onlyUSD, err := wayforpay.CurrencyRates(ctx, 1519885604, "usd")
```

1. `rates.Date` can differ from the requested date: WayForPay returns the nearest available rates.
2. Each rate is the price of **1 unit of the currency in UAH**.
3. These are WayForPay's own rates, **not the official NBU exchange rate**.
4. The response is **not signed**, unlike webhooks; trust is limited to TLS.
5. If the requested currency is not in the response, `ByCurrency` is empty and no error is returned.
6. Caching is up to your application: every call makes a live request.
7. A non-positive date or a currency that is not exactly three letters gives an `*ArgumentError` and sends nothing; an API-level failure gives an `*APIError`; a network failure is a wrapped transport error. A body that is not an object, or rates that are not numbers, give an `*APIError` with the message `Malformed currency rates response`.

---

## Errors

| Type | When |
|---|---|
| `*wayforpay.ArgumentError` | Invalid input; nothing was sent |
| `*wayforpay.APIError` | WayForPay answered with an HTTP error status, a reason code that is neither success nor pending, or a webhook with a missing field |
| `wayforpay.ErrSignatureMismatch` | A webhook whose signature does not verify (a sentinel, matched with `errors.Is`) |
| `*wayforpay.UnexpectedResponseError` | A 2xx response whose body is not a JSON object |
| a wrapped transport error | The request could not be sent: `wayforpay: send API request: ...` |

`APIError` carries `Message`, `Reason` (a `ReasonCode`, zero when the response had none), `Response` (the decoded body, or `status` and `body` for an HTTP error) and `Err`, which `Unwrap` returns.

```go
_, err := wayforpay.Refund(ctx, "ORDER_123", 50.00, "UAH", "Customer return")

var apiErr *wayforpay.APIError
var argErr *wayforpay.ArgumentError
switch {
case errors.As(err, &apiErr):
	log.Printf("declined: %s (reason %s)", apiErr.Message, apiErr.Reason)
case errors.As(err, &argErr):
	log.Printf("bad input: %s", argErr.Message)
case err != nil:
	return err
}
```

---

## Webhooks

WayForPay posts payment status updates to the `Service` URL. The package verifies the signature, dispatches a `CallbackReceived` event and answers with the signed acknowledgment.

**Option A: the built-in handler**

Mount `wayforpay.Webhook` with `route.Handle` in `routes/api.go`. Use `route.Handle`, not `route.Post`: a `route.Post` route reads the form body before the handler runs, so a `multipart/form-data` webhook would arrive empty. The API group has no CSRF check.

```go
func API(route *routing.Router, cfg *config.Config) {
	route.Handle("POST /wayforpay/callback", wayforpay.Webhook)
}
```

The URL is then `/api/wayforpay/callback`. The handler answers:

| Status | Body | When |
|---|---|---|
| 200 | `{"orderReference":..,"status":"accept","time":..,"signature":..}` | The signature verified and every listener succeeded |
| 400 | `{"status":"error","message":..}` | A missing field, or a listener returned an `*APIError` |
| 403 | `{"status":"error","message":"Invalid signature"}` | The signature does not verify |
| 500 | `{"message":"Server Error"}` | Any other error, including a listener's; it is passed to `laravel.Report` first |

Listen for the event. List the listener in the application's options:

```go
var All = []laravel.Listener{
	laravel.Listen(MarkOrderPaid),
}

func MarkOrderPaid(ctx context.Context, e wayforpay.CallbackReceived) error {
	if e.Data["transactionStatus"] == "Approved" {
		// Update the order status
	}
	return nil
}
```

`e.Data` is the decoded payload as WayForPay sent it: strings, `int64`, `float64`, `bool`, `nil`, `map[string]any` and `[]any`. A listener that returns an error makes WayForPay see a failure, so it retries; an `*APIError` or `ErrSignatureMismatch` gets 400 or 403 instead of 500.

To handle the work in a queue, build the job yourself with `laravel.ListenQueued` and copy the fields it needs out of `Data` ([ADR 0012](docs/adr/0012-callback-event-is-a-plain-struct.md)).

**Option B: your own handler**

`HandleWebhookRequest` reads the raw body, so a body without a JSON `Content-Type` is not corrupted, and the request's context carries the application:

```go
func Callback(w http.ResponseWriter, r *http.Request) {
	ack, err := wayforpay.HandleWebhookRequest(r)
	if err != nil {
		http.Error(w, "rejected", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ack)
}
```

Mount it with `route.Handle` too. `Acknowledgment`'s JSON fields are in the order WayForPay expects. `HandleWebhook(ctx, data)` takes a payload you have already decoded.

### What the package does not check for you

These three points are findings NEW-2, NEW-3 and SEC-04 of the package's security review.

#### A response without an error is not a paid order

A response whose `reasonCode` is missing, not a number, or a number WayForPay does not document counts as success: the package only turns documented failure codes into an `*APIError`. After `Charge`, `HoldCharge`, `CheckStatus` and the other API calls, look at `transactionStatus` (`ParseTransactionStatus`, `IsSuccess`, `IsFinal`, `IsHold`) instead of relying on `err == nil`.

#### A webhook is acknowledged even when nobody listens

If no listener is registered for `CallbackReceived`, the webhook still gets `accept`. WayForPay then stops retrying and the payment is recorded nowhere. Register the listener, and test that the event reaches it.

#### Check the amount and currency against your order

The signature proves that WayForPay sent the payload, not that it matches the order you meant to be paid. In the listener, look the order up by its exact `orderReference` and compare `amount` and `currency` with it before marking it paid. Compare `merchantAccount` with your configured account as well. `amount` arrives as a string, an `int64` or a `float64`, depending on how WayForPay encoded it:

```go
func amountOf(v any) (float64, bool) {
	switch v := v.(type) {
	case float64:
		return v, true
	case int64:
		return float64(v), true
	case string:
		f, err := strconv.ParseFloat(v, 64)
		return f, err == nil
	}
	return 0, false
}

func MarkOrderPaid(ctx context.Context, e wayforpay.CallbackReceived) error {
	order, err := orders.ByReference(ctx, e.Data["orderReference"].(string))
	if err != nil {
		return err
	}
	amount, ok := amountOf(e.Data["amount"])
	if !ok || amount != order.Amount || e.Data["currency"] != order.Currency {
		return fmt.Errorf("webhook for %s does not match the order", order.Reference)
	}
	return order.MarkPaid(ctx)
}
```

---

## Marketplace Integration (MMS API)

The MMS (Merchant Management System) API lets marketplace platforms manage sub-merchants and partners, set compensation (payout) methods and query balances.

### Partner Management

#### Register a new partner

```go
// Compensation through a card
partner := wayforpay.Partner{
	PartnerCode: "PARTNER_001",
	Site:        "https://partner-shop.com",
	Phone:       "+380501234567",
	Email:       "partner@example.com",
	Description: "Partner shop description",
	CompensationCard: &wayforpay.CompensationCard{
		Number:   "4111111111111111",
		ExpMonth: "12",
		ExpYear:  "25",
		CVV:      "123",
		Holder:   "PARTNER NAME",
	},
}

// Compensation through a bank account
partner = wayforpay.Partner{
	PartnerCode: "PARTNER_002",
	Site:        "https://partner-shop.com",
	Phone:       "+380501234567",
	Email:       "partner@example.com",
	CompensationAccount: &wayforpay.CompensationAccount{
		IBAN: "UA213223130000026007233566001",
		OKPO: "12345678",
		Name: "FOP Partner Name",
	},
}

// Compensation through a tokenized card
partner = wayforpay.Partner{
	PartnerCode:           "PARTNER_003",
	Site:                  "https://partner-shop.com",
	Phone:                 "+380501234567",
	Email:                 "partner@example.com",
	CompensationCardToken: "card_token_from_wayforpay",
}

res, err := wayforpay.AddPartner(ctx, partner)
```

#### Query partner info

```go
info, err := wayforpay.PartnerInfo(ctx, "PARTNER_001")
```

#### Update partner details

`PartnerUpdate` holds the fields that can change; an empty field is left unchanged. Fields are sent in the order the struct declares them.

```go
_, err := wayforpay.UpdatePartner(ctx, "PARTNER_001", wayforpay.PartnerUpdate{
	Phone:                 "+380509876543",
	Email:                 "new-email@example.com",
	CompensationCardToken: "new_token",
})
```

`UpdatePartner` does no validation of its own; WayForPay validates the update.

### Merchant Management

#### Register a sub-merchant

```go
res, err := wayforpay.AddMerchant(ctx, wayforpay.Merchant{
	Site:        "https://sub-merchant.com",
	Phone:       "+380501234567",
	Email:       "merchant@example.com",
	Description: "Sub-merchant description",
	CompensationCard: &wayforpay.CompensationCard{
		Number: "4111111111111111",
	},
})
```

#### Query merchant info

Needs the sub-merchant's account ID and secret key:

```go
info, err := wayforpay.MerchantInfo(ctx, "sub_merchant_account", "sub_merchant_secret_key")
```

### Balance and Reporting

```go
balance, err := wayforpay.MerchantBalance(ctx, "")

// With a date filter, dd.mm.yyyy
balance, err = wayforpay.MerchantBalance(ctx, "01.01.2026")
```

---

## Sensitive data

`Card`, `CardToken`, `CompensationCard`, `CompensationAccount`, `AccountTransfer`, `Partner`, `Merchant`, `PartnerUpdate` and `Config` implement `fmt.Formatter` and `slog.LogValuer`, so `%v`, `%+v`, `%#v` and `slog` print the card number (all but the last four digits), CVV, `recToken` (all but the first six and last four characters), IBAN, OKPO, compensation card token and secret key masked. The fields that hold them are tagged `json:"-"`, and `CardToken` masks itself in `encoding/json`. A short IBAN (8 characters or fewer) and a short OKPO (2 or fewer) are masked entirely. `%#v` prints the masked view type, such as `wayforpay.maskedCard{...}`, not the original type.

Masking applies to printing and encoding. Request bodies carry the real values, as WayForPay needs them. `Client` is not masked: its email, phone and address print as they are.

## Testing

In your application's tests, fake the gateway with the framework's HTTP fake and register the package with test credentials. `PreventStrayRequests` makes a request that no fake matches fail the test, so nothing reaches the real gateway:

```go
func TestRefundsAnOrder(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{wayforpay.New()},
	}, laraveltest.Env(map[string]string{
		"WAYFORPAY_MERCHANT_ACCOUNT": "test_merch_n1",
		"WAYFORPAY_MERCHANT_DOMAIN":  "www.market.ua",
		"WAYFORPAY_SECRET_KEY":       "flk3409refn54t54t*FNJRET",
	}))
	fake := httpclienttest.New(client).
		Respond("api.wayforpay.com/api", httpclienttest.JSON(map[string]any{
			"transactionStatus": "Refunded",
			"reasonCode":        1100,
		})).
		PreventStrayRequests()

	res, err := wayforpay.Refund(client.Context(), "ORDER_123", 50.00, "UAH", "Customer return")

	if err != nil || res["transactionStatus"] != "Refunded" {
		t.Fatalf("res = %v, err = %v", res, err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Data()["orderReference"] == "ORDER_123"
	})
}
```

To test a webhook, post the raw body to the route with the test client, and use `eventtest.New(client)` to assert that `wayforpay.CallbackReceived` was dispatched. `test_merch_n1` and its key are WayForPay's published test credentials.

The package's own `Example` functions run under `go test` and show `Purchase`, `Refund` and `HandleWebhook` against a faked transport.

---

## Behaviour you should know

**Requests**

- Request bodies are encoded by the package's own JSON encoder, which escapes `/` and non-ASCII characters, and sent with `httpclient.Body(b, "application/json")`. The framework's `httpclient.JSON` escapes differently, so it is not used; the fixtures pin the exact bytes.
- The timeout is `Config.Timeout` for each call. The package does not retry.
- Amounts that are `NaN` or infinite give an `*ArgumentError` instead of a signature over `"NAN"`. This covers `Transaction.Amount`, `Product.Price`, `RegularAmount`, `AccountTransfer.Amount` and the amount arguments of `Refund`, `CancelHold`, `Settle` and `P2PCredit`.
- An explicit zero for `OrderTimeout`, `OrderLifetime`, `RegularCount`, `RegularAmount` and `HoldTimeout` is omitted, not rejected (see [Conventions](#conventions)).
- `Purchase` and `Hold` send `orderTimeout` 49000 and `defaultPaymentSystem` `card`, and `CreateInvoice` sends `orderTimeout` 86400, unless the transaction sets its own `OrderTimeout` or `DefaultPaymentSystem`.
- `Verify` and `VerifyFormData` always validate `Return`; `Service` is validated only when set. `Purchase` and `Hold` treat both `""` and `"0"` as not set, and so do `CreateInvoice` and the charge functions for their `serviceURL`.
- `MerchantBalance` takes its date as `dd.mm.yyyy`; any other format is an `*ArgumentError`.
- Text that is not valid UTF-8 in a form value is replaced with U+FFFD, one per run of bad bytes, when the HTML is escaped.

**Responses**

- A response body that is not a JSON object (HTML, an empty body, a list, a string, a number) gives an `*UnexpectedResponseError` with `API response is not a JSON object` (`MMS API ...` for the marketplace calls). If `reason` is present but is not a string, the reason code's description is the message instead.
- An HTTP status of 400 or above gives an `*APIError` with the status and body in `Response`.

**Client IP**

- `Charge`, `HoldCharge` and the token charges send `clientIpAddress` when the transaction has a `Client`. The address comes from the `CaptureClientIP` middleware, which the package adds to the `web` and `api` groups; it is stored with `context.WithValue`, so it does not reach jobs or commands. There, and on routes outside those groups, the value is `127.0.0.1` ([ADR 0014](docs/adr/0014-client-ip-via-request-context.md)).

**Webhooks**

- The body is decoded from its raw bytes (JSON, `application/x-www-form-urlencoded`, `multipart/form-data`, or anything else), so input middleware such as `TrimStrings` never changes the signed values. A form whose only field name is the JSON body is accepted too.
- Form and multipart bodies keep only the first `SERVER_MAX_INPUT_VARS` fields (default 1000, from the application's configuration). The multipart reader accepts CRLF line endings only, finds `boundary` case-sensitively and refuses boundaries longer than 70 bytes.
- JSON nested deeper than 511 arrays and objects is treated as not JSON.
- A JSON list body is treated as an object with no `merchantAccount` and gets 400.
- An array or object in a signed field other than `merchantSignature` gives 400 `Invalid webhook field: <name>`, before the signature is checked; an array `merchantSignature` counts as missing and gives 400.
- If the route is mounted with `route.Post`, the framework has already consumed a multipart body and the handler sees none of its fields: the answer is 400 `Missing required webhook field: merchantAccount`.
- **A blank secret key rejects every webhook** with 403, and no event is dispatched. Outgoing requests are still signed with the key you configured.
- **A signed field that contains `;` is rejected** with 403, except `orderReference`. The signed string joins its fields with `;` and does not escape it, so a `;` inside a product name or an order reference of a payment form could shift the field boundaries until that form's signature verified as an `Approved` webhook for another order. WayForPay never sends `;` in the other seven fields. An `orderReference` with `;` is accepted, because merchants may use one.
- A listener's error is returned by `HandleWebhook` as it is, so with `Webhook` it becomes a 500 and WayForPay retries.

## Verification

Request bodies, signatures, form HTML, webhook answers and error messages are checked byte for byte against frozen fixtures in `testdata/fixtures`: 86 request cases, 20 form cases, 43 webhook cases and 7 webhook error cases. Each test asserts how many fixtures it checked, so a new fixture cannot slip past it.

```bash
go test -race ./...
```

## Architecture decisions

The decisions behind the design are in [`docs/adr`](docs/adr/README.md).

## License

MIT. See [LICENSE.md](LICENSE.md).
