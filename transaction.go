package wayforpay

import "github.com/AratKruglik/wayforpay-laravel-go/internal/wire"

// Hold timeout bounds, in seconds, that WayForPay accepts.
const (
	HoldTimeoutMin = 60
	HoldTimeoutMax = 1728000
)

// Transaction is an order to pay for. A zero optional field is not sent.
type Transaction struct {
	OrderReference string
	Amount         float64
	Currency       string
	// OrderDate is a Unix timestamp.
	OrderDate int64
	Products  []Product
	Client    *Client

	PaymentSystems       string
	DefaultPaymentSystem string
	OrderTimeout         int
	OrderLifetime        int
	RegularMode          string
	RegularOn            string
	DateNext             string
	DateEnd              string
	RegularCount         int
	RegularAmount        float64
	// HoldTimeout is in seconds, between HoldTimeoutMin and HoldTimeoutMax.
	HoldTimeout int
}

// Validate reports the first invalid field.
func (t Transaction) Validate() error {
	if err := validateOrderReference(t.OrderReference); err != nil {
		return err
	}
	if err := validateFinite(t.Amount, "Amount"); err != nil {
		return err
	}
	if t.Amount <= 0 {
		return argumentf("Amount must be greater than 0")
	}
	if err := validateCurrency(t.Currency); err != nil {
		return err
	}
	if t.OrderDate <= 0 {
		return argumentf("Order date must be a valid Unix timestamp")
	}
	if t.OrderTimeout < 0 {
		return argumentf("Order timeout must be greater than 0")
	}
	if t.OrderLifetime < 0 {
		return argumentf("Order lifetime must be greater than 0")
	}
	if err := validateFinite(t.RegularAmount, "Regular amount"); err != nil {
		return err
	}
	if t.RegularAmount < 0 {
		return argumentf("Regular amount must be greater than 0")
	}
	if t.RegularCount < 0 {
		return argumentf("Regular count must be at least 1")
	}
	if t.HoldTimeout != 0 && (t.HoldTimeout < HoldTimeoutMin || t.HoldTimeout > HoldTimeoutMax) {
		return argumentf("Hold timeout must be between %d and %d", HoldTimeoutMin, HoldTimeoutMax)
	}
	for _, product := range t.Products {
		if err := product.Validate(); err != nil {
			return err
		}
	}
	if t.Client != nil {
		return t.Client.Validate()
	}
	return nil
}

func (t Transaction) products() ([]Product, error) {
	if len(t.Products) == 0 {
		return nil, argumentf("Transaction must have at least one product")
	}
	return t.Products, nil
}

// Product is a line of a Transaction.
type Product struct {
	Name  string
	Price float64
	Count int
}

// Validate reports the first invalid field.
func (p Product) Validate() error {
	if isBlank(p.Name) {
		return argumentf("Product name cannot be empty")
	}
	if len(p.Name) > 255 {
		return argumentf("Product name is too long (max 255 characters)")
	}
	if err := validateFinite(p.Price, "Product price"); err != nil {
		return err
	}
	if p.Price < 0 {
		return argumentf("Product price cannot be negative")
	}
	if p.Count < 1 {
		return argumentf("Product count must be at least 1")
	}
	return nil
}

func (p Product) fields() *wire.Array {
	a := &wire.Array{}
	a.Set("name", p.Name)
	a.Set("price", p.Price)
	a.Set("count", p.Count)
	return a
}

// Client is the payer. A zero field is not sent.
type Client struct {
	FirstName string
	LastName  string
	Email     string
	Phone     string
	Address   string
	City      string
	// Country is an ISO code of 2 or 3 capital letters.
	Country string
}

// Validate reports the first invalid field.
func (c Client) Validate() error {
	if c.Email != "" {
		if err := validateEmail(c.Email); err != nil {
			return err
		}
	}
	if c.Phone != "" {
		if err := validatePhone(c.Phone); err != nil {
			return err
		}
	}
	if len(c.FirstName) > 100 {
		return argumentf("First name is too long (max 100 characters)")
	}
	if len(c.LastName) > 100 {
		return argumentf("Last name is too long (max 100 characters)")
	}
	if c.Country != "" && !countryPattern.MatchString(c.Country) {
		return argumentf("Country must be a 2-3 letter ISO code")
	}
	return nil
}

func (c Client) fields() *wire.Array {
	a := &wire.Array{}
	setNonEmpty(a,
		"clientFirstName", c.FirstName,
		"clientLastName", c.LastName,
		"clientEmail", c.Email,
		"clientPhone", c.Phone,
		"clientAddress", c.Address,
		"clientCity", c.City,
		"clientCountry", c.Country,
	)
	return a
}
