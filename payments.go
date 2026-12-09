package wayforpay

import (
	"cmp"
	"context"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

const (
	invoiceTimeout = 86400

	holdTimeoutNotAllowedMessage = "HoldTimeout is only supported for hold (AUTH) operations. Use Hold, HoldFormData or HoldCharge." +
		" For token-based holds use HoldChargeWithToken."
	holdTimeoutRangeMessage = "Hold timeout must be between 60 and 1728000 seconds." +
		" Check Transaction.HoldTimeout or WAYFORPAY_HOLD_TIMEOUT."
)

// CreateInvoice creates an invoice WayForPay sends to the client. A serviceURL
// of "" or "0" is not sent; it is not validated.
func CreateInvoice(ctx context.Context, tx Transaction, serviceURL string) (map[string]any, error) {
	p := from(ctx)
	if err := tx.Validate(); err != nil {
		return nil, err
	}
	data, err := p.transactionFields(tx, false)
	if err != nil {
		return nil, err
	}
	data.Set("transactionType", "CREATE_INVOICE")
	data.Set("apiVersion", 1)
	data.Merge(arrayOf(
		"merchantAuthType", "SimpleSignature",
		"merchantSignature", p.signer().forPurchase(data),
		"orderTimeout", cmp.Or(tx.OrderTimeout, invoiceTimeout),
	))
	if tx.Client != nil {
		data.Merge(tx.Client.fields())
	}
	if truthy(serviceURL) {
		data.Set("serviceUrl", serviceURL)
	}
	return p.post(ctx, apiURL, "API", data)
}

// RemoveInvoice cancels an invoice.
func RemoveInvoice(ctx context.Context, orderReference string) (map[string]any, error) {
	p := from(ctx)
	data := arrayOf(
		"transactionType", "REMOVE_INVOICE",
		"merchantAccount", p.cfg.MerchantAccount,
		"orderReference", orderReference,
		"apiVersion", 1,
	)
	data.Set("merchantSignature", p.signer().forRemoveInvoice(data))
	return p.post(ctx, apiURL, "API", data)
}

// Charge debits card. A serviceURL of "" or "0" is not sent.
func Charge(ctx context.Context, tx Transaction, card Card, serviceURL string) (map[string]any, error) {
	return from(ctx).charge(ctx, tx, card, false, serviceURL)
}

// HoldCharge blocks the amount on card until Settle or CancelHold.
func HoldCharge(ctx context.Context, tx Transaction, card Card, serviceURL string) (map[string]any, error) {
	return from(ctx).charge(ctx, tx, card, true, serviceURL)
}

// ChargeWithToken debits the card behind a recurring token.
func ChargeWithToken(ctx context.Context, tx Transaction, token CardToken, serviceURL string) (map[string]any, error) {
	return from(ctx).charge(ctx, tx, token, false, serviceURL)
}

// HoldChargeWithToken blocks the amount on the card behind a recurring token.
func HoldChargeWithToken(ctx context.Context, tx Transaction, token CardToken, serviceURL string) (map[string]any, error) {
	return from(ctx).charge(ctx, tx, token, true, serviceURL)
}

type payable interface {
	Validate() error
	fields() *wire.Array
}

func (p *Package) charge(ctx context.Context, tx Transaction, source payable, hold bool, serviceURL string) (map[string]any, error) {
	if err := tx.Validate(); err != nil {
		return nil, err
	}
	if err := source.Validate(); err != nil {
		return nil, err
	}
	data, err := p.transactionFields(tx, hold)
	if err != nil {
		return nil, err
	}
	data.Set("transactionType", "CHARGE")
	data.Set("merchantTransactionType", transactionType(hold))
	data.Set("merchantTransactionSecureType", "AUTO")
	data.Set("apiVersion", 1)
	data.Merge(source.fields())
	data.Set("merchantSignature", p.signer().forCharge(data))
	if tx.Client != nil {
		data.Merge(tx.Client.fields())
		data.Set("clientIpAddress", clientIP(ctx))
	}
	if truthy(serviceURL) {
		data.Set("serviceUrl", serviceURL)
	}
	return p.post(ctx, apiURL, "API", data)
}

func transactionType(hold bool) string {
	if hold {
		return "AUTH"
	}
	return "SALE"
}

// transactionFields returns the fields every purchase, charge and invoice sends.
func (p *Package) transactionFields(tx Transaction, hold bool) (*wire.Array, error) {
	products, err := tx.products()
	if err != nil {
		return nil, err
	}
	names, counts, prices := make([]any, len(products)), make([]any, len(products)), make([]any, len(products))
	for i, product := range products {
		names[i], counts[i], prices[i] = product.Name, product.Count, product.Price
	}
	data := arrayOf(
		"merchantAccount", p.cfg.MerchantAccount,
		"merchantDomainName", p.cfg.MerchantDomain,
		"orderReference", tx.OrderReference,
		"orderDate", tx.OrderDate,
		"amount", tx.Amount,
		"currency", tx.Currency,
		"productName", names,
		"productCount", counts,
		"productPrice", prices,
	)
	setIf := func(key string, value any, set bool) {
		if set {
			data.Set(key, value)
		}
	}
	setIf("paymentSystems", tx.PaymentSystems, tx.PaymentSystems != "")
	setIf("defaultPaymentSystem", tx.DefaultPaymentSystem, tx.DefaultPaymentSystem != "")
	setIf("orderTimeout", tx.OrderTimeout, tx.OrderTimeout != 0)
	setIf("orderLifetime", tx.OrderLifetime, tx.OrderLifetime != 0)
	setIf("regularMode", tx.RegularMode, tx.RegularMode != "")
	setIf("regularOn", tx.RegularOn, tx.RegularOn != "")
	setIf("dateNext", tx.DateNext, tx.DateNext != "")
	setIf("dateEnd", tx.DateEnd, tx.DateEnd != "")
	setIf("regularCount", tx.RegularCount, tx.RegularCount != 0)
	setIf("regularAmount", tx.RegularAmount, tx.RegularAmount != 0)

	if !hold {
		if tx.HoldTimeout != 0 {
			return nil, &ArgumentError{Message: holdTimeoutNotAllowedMessage}
		}
		return data, nil
	}
	timeout := cmp.Or(tx.HoldTimeout, p.cfg.DefaultHoldTimeout)
	if timeout != 0 && (timeout < HoldTimeoutMin || timeout > HoldTimeoutMax) {
		return nil, &ArgumentError{Message: holdTimeoutRangeMessage}
	}
	setIf("holdTimeout", timeout, timeout != 0)
	return data, nil
}

// CheckStatus returns a transaction's current state.
func CheckStatus(ctx context.Context, orderReference string) (map[string]any, error) {
	p := from(ctx)
	data := arrayOf(
		"transactionType", "CHECK_STATUS",
		"merchantAccount", p.cfg.MerchantAccount,
		"orderReference", orderReference,
		"apiVersion", 1,
	)
	data.Set("merchantSignature", p.signer().forCheckStatus(data))
	return p.post(ctx, apiURL, "API", data)
}

// Refund returns amount of a settled payment.
func Refund(ctx context.Context, orderReference string, amount float64, currency, comment string) (map[string]any, error) {
	p := from(ctx)
	if err := validateFinite(amount, "Amount"); err != nil {
		return nil, err
	}
	data := arrayOf(
		"transactionType", "REFUND",
		"merchantAccount", p.cfg.MerchantAccount,
		"orderReference", orderReference,
		"amount", amount,
		"currency", currency,
		"comment", comment,
		"apiVersion", 1,
	)
	data.Set("merchantSignature", p.signer().forRefund(data))
	return p.post(ctx, apiURL, "API", data)
}

// CancelHold releases a hold; an empty comment becomes "Hold cancelled".
func CancelHold(ctx context.Context, orderReference string, amount float64, currency, comment string) (map[string]any, error) {
	return Refund(ctx, orderReference, amount, currency, cmp.Or(comment, "Hold cancelled"))
}

// P2PCredit pays amount out to a card. An empty rec2Token is sent as null.
func P2PCredit(ctx context.Context, orderReference string, amount float64, currency, cardBeneficiary, rec2Token string) (map[string]any, error) {
	p := from(ctx)
	if err := validateFinite(amount, "Amount"); err != nil {
		return nil, err
	}
	var token any
	if rec2Token != "" {
		token = rec2Token
	}
	data := arrayOf(
		"transactionType", "P2P_CREDIT",
		"merchantAccount", p.cfg.MerchantAccount,
		"orderReference", orderReference,
		"amount", amount,
		"currency", currency,
		"cardBeneficiary", cardBeneficiary,
		"rec2Token", token,
		"apiVersion", 1,
	)
	data.Set("merchantSignature", p.signer().forP2PCredit(data))
	return p.post(ctx, apiURL, "API", data)
}

// Settle captures amount of a hold; products, when given, are sent unsigned.
func Settle(ctx context.Context, orderReference string, amount float64, currency string, products []Product) (map[string]any, error) {
	p := from(ctx)
	if err := validateFinite(amount, "Amount"); err != nil {
		return nil, err
	}
	for _, product := range products {
		if err := product.Validate(); err != nil {
			return nil, err
		}
	}
	data := arrayOf(
		"transactionType", "SETTLE",
		"merchantAccount", p.cfg.MerchantAccount,
		"orderReference", orderReference,
		"amount", amount,
		"currency", currency,
		"apiVersion", 1,
	)
	data.Set("merchantSignature", p.signer().forSettle(data))
	if len(products) > 0 {
		names, prices, counts := make([]any, len(products)), make([]any, len(products)), make([]any, len(products))
		for i, product := range products {
			names[i], prices[i], counts[i] = product.Name, product.Price, product.Count
		}
		data.Set("productName", names)
		data.Set("productPrice", prices)
		data.Set("productCount", counts)
	}
	return p.post(ctx, apiURL, "API", data)
}

// P2PAccount pays a transfer out to a bank account.
func P2PAccount(ctx context.Context, transfer AccountTransfer) (map[string]any, error) {
	p := from(ctx)
	if err := transfer.Validate(); err != nil {
		return nil, err
	}
	data := arrayOf(
		"transactionType", "P2P_ACCOUNT",
		"merchantAccount", p.cfg.MerchantAccount,
		"apiVersion", 1,
	)
	data.Merge(transfer.fields())
	data.Set("merchantSignature", p.signer().forP2PAccount(arrayOf(
		"merchantAccount", p.cfg.MerchantAccount,
		"orderReference", transfer.OrderReference,
		"amount", transfer.Amount,
		"currency", transfer.Currency,
		"iban", transfer.IBAN,
		"okpo", transfer.OKPO,
		"accountName", transfer.AccountName,
	)))
	return p.post(ctx, apiURL, "API", data)
}

// truthy reports whether s is set: neither "" nor "0".
func truthy(s string) bool { return s != "" && s != "0" }
