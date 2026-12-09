package wayforpay

import (
	"fmt"
	"log/slog"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

// Partner is an MMS partner. A zero optional field is not sent. fmt, slog and encoding/json show its card token masked.
type Partner struct {
	PartnerCode           string
	Site                  string
	Phone                 string
	Email                 string
	Description           string
	CompensationCard      *CompensationCard
	CompensationAccount   *CompensationAccount
	CompensationCardToken string `json:"-"`
}

// Validate reports the first invalid field.
func (p Partner) Validate() error {
	if isBlank(p.PartnerCode) {
		return argumentf("Partner code cannot be empty")
	}
	return validateContact(p.Site, p.Phone, p.Email, p.CompensationCard, p.CompensationAccount)
}

func (p Partner) fields() *wire.Array {
	a := &wire.Array{}
	setNonEmpty(a, "partnerCode", p.PartnerCode)
	addContact(a, p.Site, p.Phone, p.Email, p.Description, p.CompensationCardToken, p.CompensationCard, p.CompensationAccount)
	return a
}

// Merchant is an MMS merchant. A zero optional field is not sent. fmt, slog and encoding/json show its card token masked.
type Merchant struct {
	Site                  string
	Phone                 string
	Email                 string
	Description           string
	CompensationCard      *CompensationCard
	CompensationAccount   *CompensationAccount
	CompensationCardToken string `json:"-"`
}

// Validate reports the first invalid field.
func (m Merchant) Validate() error {
	return validateContact(m.Site, m.Phone, m.Email, m.CompensationCard, m.CompensationAccount)
}

func (m Merchant) fields() *wire.Array {
	a := &wire.Array{}
	addContact(a, m.Site, m.Phone, m.Email, m.Description, m.CompensationCardToken, m.CompensationCard, m.CompensationAccount)
	return a
}

type maskedPartner Partner

func (p Partner) masked() maskedPartner {
	p.CompensationCardToken = maskToken(p.CompensationCardToken)
	return maskedPartner(p)
}

// Format prints p with its card token masked.
func (p Partner) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), p.masked())
}

// LogValue logs p with its card token masked.
func (p Partner) LogValue() slog.Value { return slog.AnyValue(p.masked()) }

type maskedMerchant Merchant

func (m Merchant) masked() maskedMerchant {
	m.CompensationCardToken = maskToken(m.CompensationCardToken)
	return maskedMerchant(m)
}

// Format prints m with its card token masked.
func (m Merchant) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), m.masked())
}

// LogValue logs m with its card token masked.
func (m Merchant) LogValue() slog.Value { return slog.AnyValue(m.masked()) }

func validateContact(site, phone, email string, card *CompensationCard, account *CompensationAccount) error {
	if err := validateURL(site, "Site"); err != nil {
		return err
	}
	if err := validatePhone(phone); err != nil {
		return err
	}
	if err := validateEmail(email); err != nil {
		return err
	}
	if card != nil {
		if err := card.Validate(); err != nil {
			return err
		}
	}
	if account != nil {
		return account.Validate()
	}
	return nil
}

func addContact(a *wire.Array, site, phone, email, description, cardToken string, card *CompensationCard, account *CompensationAccount) {
	setNonEmpty(a,
		"site", site,
		"phone", phone,
		"email", email,
		"description", description,
		"compensationCardToken", cardToken,
	)
	if card != nil {
		a.Union(card.fields())
	}
	if account != nil {
		a.Union(account.fields())
	}
}

// CompensationAccount is the bank account an MMS partner or merchant is paid out to.
// fmt, slog and encoding/json show its IBAN and OKPO masked.
type CompensationAccount struct {
	IBAN string `json:"-"`
	OKPO string `json:"-"`
	Name string
	MFO  string
}

// Validate reports the first invalid field.
func (c CompensationAccount) Validate() error {
	if err := validateIBAN(c.IBAN); err != nil {
		return err
	}
	if err := validateOKPO(c.OKPO); err != nil {
		return err
	}
	if isBlank(c.Name) {
		return argumentf("Account name cannot be empty")
	}
	if c.MFO != "" && !mfoPattern.MatchString(c.MFO) {
		return argumentf("MFO must be 6 digits")
	}
	return nil
}

func (c CompensationAccount) fields() *wire.Array {
	a := &wire.Array{}
	setNonEmpty(a,
		"compensationAccountIban", c.IBAN,
		"compensationAccountMfo", c.MFO,
		"compensationAccountOkpo", c.OKPO,
		"compensationAccountName", c.Name,
	)
	return a
}

type maskedCompensationAccount CompensationAccount

func (c CompensationAccount) masked() maskedCompensationAccount {
	c.IBAN = maskIBAN(c.IBAN)
	c.OKPO = maskTail(c.OKPO, 2)
	return maskedCompensationAccount(c)
}

// Format prints c with its IBAN and OKPO masked.
func (c CompensationAccount) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), c.masked())
}

// LogValue logs c with its IBAN and OKPO masked.
func (c CompensationAccount) LogValue() slog.Value { return slog.AnyValue(c.masked()) }

// PartnerUpdate holds the partner fields UpdatePartner changes; an empty field
// is left unchanged. fmt, slog and encoding/json show its card number, CVV,
// card token, IBAN and OKPO masked.
type PartnerUpdate struct {
	Site                     string
	Phone                    string
	Email                    string
	Description              string
	CompensationCardNumber   string `json:"-"`
	CompensationCardExpYear  string
	CompensationCardExpMonth string
	CompensationCardCVV      string `json:"-"`
	CompensationCardHolder   string
	CompensationCardToken    string `json:"-"`
	CompensationAccount      string `json:"-"`
	CompensationAccountIBAN  string `json:"-"`
	CompensationAccountMFO   string
	CompensationAccountOKPO  string `json:"-"`
	CompensationAccountName  string
}

func (u PartnerUpdate) fields() *wire.Array {
	a := &wire.Array{}
	setNonEmpty(a,
		"site", u.Site,
		"phone", u.Phone,
		"email", u.Email,
		"description", u.Description,
		"compensationCardNumber", u.CompensationCardNumber,
		"compensationCardExpYear", u.CompensationCardExpYear,
		"compensationCardExpMonth", u.CompensationCardExpMonth,
		"compensationCardCvv", u.CompensationCardCVV,
		"compensationCardHolder", u.CompensationCardHolder,
		"compensationCardToken", u.CompensationCardToken,
		"compensationAccount", u.CompensationAccount,
		"compensationAccountIban", u.CompensationAccountIBAN,
		"compensationAccountMfo", u.CompensationAccountMFO,
		"compensationAccountOkpo", u.CompensationAccountOKPO,
		"compensationAccountName", u.CompensationAccountName,
	)
	return a
}

type maskedPartnerUpdate PartnerUpdate

func (u PartnerUpdate) masked() maskedPartnerUpdate {
	u.CompensationCardNumber = maskTail(u.CompensationCardNumber, 4)
	u.CompensationCardCVV = maskCVV(u.CompensationCardCVV)
	u.CompensationCardToken = maskToken(u.CompensationCardToken)
	u.CompensationAccount = maskTail(u.CompensationAccount, 4)
	u.CompensationAccountIBAN = maskIBAN(u.CompensationAccountIBAN)
	u.CompensationAccountOKPO = maskTail(u.CompensationAccountOKPO, 2)
	return maskedPartnerUpdate(u)
}

// Format prints u with its sensitive fields masked.
func (u PartnerUpdate) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), u.masked())
}

// LogValue logs u with its sensitive fields masked.
func (u PartnerUpdate) LogValue() slog.Value { return slog.AnyValue(u.masked()) }
