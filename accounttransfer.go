package wayforpay

import (
	"fmt"
	"log/slog"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

// AccountTransfer is a P2P transfer to a Ukrainian bank account. fmt, slog and encoding/json show its IBAN and OKPO masked.
type AccountTransfer struct {
	OrderReference string
	Amount         float64
	// Currency must be "UAH".
	Currency    string
	IBAN        string `json:"-"`
	OKPO        string `json:"-"`
	AccountName string

	Description       string
	ServiceURL        string
	RecipientLastName string
	RecipientPhone    string
	RecipientEmail    string
}

// Validate reports the first invalid field.
func (t AccountTransfer) Validate() error {
	if err := validateOrderReference(t.OrderReference); err != nil {
		return err
	}
	if err := validateFinite(t.Amount, "Amount"); err != nil {
		return err
	}
	if t.Amount <= 0 {
		return argumentf("Amount must be greater than 0")
	}
	if t.Currency != "UAH" {
		return argumentf("P2P_ACCOUNT transfers only support UAH currency")
	}
	if err := validateIBAN(t.IBAN); err != nil {
		return err
	}
	if err := validateOKPO(t.OKPO); err != nil {
		return err
	}
	if isBlank(t.AccountName) {
		return argumentf("Account name cannot be empty")
	}
	if t.ServiceURL != "" {
		if err := validateURL(t.ServiceURL, "Service URL"); err != nil {
			return err
		}
	}
	if t.RecipientEmail != "" && !wire.ValidateEmail(t.RecipientEmail) {
		return argumentf("Invalid recipient email format")
	}
	return nil
}

func (t AccountTransfer) fields() *wire.Array {
	a := &wire.Array{}
	a.Set("orderReference", t.OrderReference)
	a.Set("amount", t.Amount)
	setNonEmpty(a,
		"currency", t.Currency,
		"iban", t.IBAN,
		"okpo", t.OKPO,
		"accountName", t.AccountName,
		"description", t.Description,
		"serviceUrl", t.ServiceURL,
		"recipientLastName", t.RecipientLastName,
		"recipientPhone", t.RecipientPhone,
		"recipientEmail", t.RecipientEmail,
	)
	return a
}

type maskedAccountTransfer AccountTransfer

func (t AccountTransfer) masked() maskedAccountTransfer {
	t.IBAN = maskIBAN(t.IBAN)
	t.OKPO = maskTail(t.OKPO, 2)
	return maskedAccountTransfer(t)
}

// Format prints t with its IBAN and OKPO masked.
func (t AccountTransfer) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), t.masked())
}

// LogValue logs t with its IBAN and OKPO masked.
func (t AccountTransfer) LogValue() slog.Value { return slog.AnyValue(t.masked()) }
