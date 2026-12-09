package wayforpay

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

// Card is a payment card. fmt, slog and encoding/json show its number and CVV masked.
type Card struct {
	// Number may contain separators; only its digits are sent.
	Number   string `json:"-"`
	ExpMonth string
	ExpYear  string
	CVV      string `json:"-"`
	Holder   string
}

// Validate reports the first invalid field.
func (c Card) Validate() error {
	if err := validateCardNumber(stripNonDigits(c.Number)); err != nil {
		return err
	}
	if err := validateExpMonth(c.ExpMonth); err != nil {
		return err
	}
	if err := validateExpYear(c.ExpYear); err != nil {
		return err
	}
	if err := validateCVV(c.CVV); err != nil {
		return err
	}
	return validateHolder(c.Holder)
}

func (c Card) fields() *wire.Array {
	a := &wire.Array{}
	setNonEmpty(a,
		"card", stripNonDigits(c.Number),
		"expMonth", c.ExpMonth,
		"expYear", c.ExpYear,
		"cardCvv", c.CVV,
		"cardHolder", c.Holder,
	)
	return a
}

type maskedCard Card

func (c Card) masked() maskedCard {
	c.Number = maskTail(stripNonDigits(c.Number), 4)
	c.CVV = maskCVV(c.CVV)
	return maskedCard(c)
}

// Format prints c with its number and CVV masked.
func (c Card) Format(f fmt.State, verb rune) { fmt.Fprintf(f, fmt.FormatString(f, verb), c.masked()) }

// LogValue logs c with its number and CVV masked.
func (c Card) LogValue() slog.Value { return slog.AnyValue(c.masked()) }

// CardToken is a recToken WayForPay issued for a card. fmt, slog and encoding/json show it masked.
type CardToken struct {
	RecToken string
}

// Validate reports the first invalid field.
func (t CardToken) Validate() error {
	if isBlank(t.RecToken) {
		return argumentf("Card token cannot be empty")
	}
	if len(t.RecToken) > 255 {
		return argumentf("Card token cannot exceed 255 characters")
	}
	if !cardTokenPattern.MatchString(t.RecToken) {
		return argumentf("Card token contains invalid characters")
	}
	return nil
}

func (t CardToken) fields() *wire.Array {
	a := &wire.Array{}
	a.Set("recToken", t.RecToken)
	return a
}

type maskedCardToken CardToken

func (t CardToken) masked() maskedCardToken { return maskedCardToken{RecToken: maskToken(t.RecToken)} }

// Format prints t with its token masked.
func (t CardToken) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), t.masked())
}

// LogValue logs t with its token masked.
func (t CardToken) LogValue() slog.Value { return slog.AnyValue(t.masked()) }

// MarshalJSON encodes t with its token masked.
func (t CardToken) MarshalJSON() ([]byte, error) { return json.Marshal(t.masked()) }

// CompensationCard is the card an MMS partner or merchant is paid out to. fmt, slog and encoding/json show its number and CVV masked.
type CompensationCard struct {
	Number   string `json:"-"`
	ExpMonth string
	ExpYear  string
	CVV      string `json:"-"`
	Holder   string
}

// Validate reports the first invalid field.
func (c CompensationCard) Validate() error {
	if err := validateCardNumber(stripNonDigits(c.Number)); err != nil {
		return err
	}
	if c.ExpMonth != "" {
		if err := validateExpMonth(c.ExpMonth); err != nil {
			return err
		}
	}
	if c.ExpYear != "" {
		if err := validateExpYear(c.ExpYear); err != nil {
			return err
		}
	}
	if c.CVV != "" {
		if err := validateCVV(c.CVV); err != nil {
			return err
		}
	}
	return validateHolder(c.Holder)
}

func (c CompensationCard) fields() *wire.Array {
	a := &wire.Array{}
	setNonEmpty(a,
		"compensationCardNumber", stripNonDigits(c.Number),
		"compensationCardExpMonth", c.ExpMonth,
		"compensationCardExpYear", c.ExpYear,
		"compensationCardCvv", c.CVV,
		"compensationCardHolder", c.Holder,
	)
	return a
}

type maskedCompensationCard CompensationCard

func (c CompensationCard) masked() maskedCompensationCard {
	c.Number = maskTail(stripNonDigits(c.Number), 4)
	c.CVV = maskCVV(c.CVV)
	return maskedCompensationCard(c)
}

// Format prints c with its number and CVV masked.
func (c CompensationCard) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), c.masked())
}

// LogValue logs c with its number and CVV masked.
func (c CompensationCard) LogValue() slog.Value { return slog.AnyValue(c.masked()) }
