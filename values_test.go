package wayforpay_test

import (
	"math"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

const visa = "4111111111111111"

func tx(mutate ...func(*wayforpay.Transaction)) wayforpay.Transaction {
	t := wayforpay.Transaction{OrderReference: "ORD1", Amount: 100, Currency: "UAH", OrderDate: 1700000000}
	for _, m := range mutate {
		m(&t)
	}
	return t
}

func TestProductCreatesCorrectly(t *testing.T) {
	assertValid(t, wayforpay.Product{Name: "Test Item", Price: 100.50, Count: 2})
	if got := wayforpay.FieldsJSON(wayforpay.Product{Name: "Test Item", Price: 100.50, Count: 2}); got != `{"name":"Test Item","price":100.5,"count":2}` {
		t.Errorf("fields = %s", got)
	}
}

func TestProductAllowsZeroPrice(t *testing.T) {
	assertValid(t, wayforpay.Product{Name: "Free Item", Price: 0, Count: 1})
}

func TestClientHandlesOptionalFields(t *testing.T) {
	client := wayforpay.Client{FirstName: "John"}
	assertValid(t, client)
	if got := wayforpay.FieldsJSON(client); got != `{"clientFirstName":"John"}` {
		t.Errorf("fields = %s", got)
	}
}

func TestClientAcceptsValidEmailPhoneAndCountry(t *testing.T) {
	assertValid(t, wayforpay.Client{Email: "test@example.com", Phone: "+380501234567", Country: "UA"})
}

func TestTransactionManagesProducts(t *testing.T) {
	transaction := tx(func(t *wayforpay.Transaction) {
		t.Products = []wayforpay.Product{{Name: "Item 1", Price: 100, Count: 1}, {Name: "Item 2", Price: 100, Count: 1}}
	})
	assertValid(t, transaction)
	products, err := wayforpay.Products(transaction)
	if err != nil || len(products) != 2 {
		t.Fatalf("products = %v, %v", products, err)
	}
}

func TestTransactionReturnsErrorWhenNoProductsAdded(t *testing.T) {
	_, err := wayforpay.Products(tx())
	assertArgumentError(t, err, "Transaction must have at least one product")
}

func TestTransactionAcceptsValidCurrenciesAndHoldTimeoutBoundaries(t *testing.T) {
	for _, currency := range []string{"UAH", "USD", "EUR", "PLN", "GBP"} {
		assertValid(t, tx(func(t *wayforpay.Transaction) { t.Currency = currency }))
	}
	assertValid(t, tx(func(t *wayforpay.Transaction) { t.HoldTimeout = 60 }))
	assertValid(t, tx(func(t *wayforpay.Transaction) { t.HoldTimeout = 1728000 }))
	assertValid(t, tx())
}

func TestCardCreatesCorrectlyWithValidData(t *testing.T) {
	assertValid(t, wayforpay.Card{Number: visa, ExpMonth: "12", ExpYear: "25", CVV: "123", Holder: "John Doe"})
	assertValid(t, wayforpay.Card{Number: "378282246310005", ExpMonth: "12", ExpYear: "25", CVV: "1234"})
}

func TestCardFieldsReturnsCleanCardNumber(t *testing.T) {
	got := wayforpay.FieldsJSON(wayforpay.Card{Number: "4111-1111-1111-1111", ExpMonth: "12", ExpYear: "25", CVV: "123"})
	if want := `{"card":"4111111111111111","expMonth":"12","expYear":"25","cardCvv":"123"}`; got != want {
		t.Errorf("fields = %s, want %s", got, want)
	}
}

func TestCardTokenAcceptsAValidUUIDLikeToken(t *testing.T) {
	token := wayforpay.CardToken{RecToken: "550e8400-e29b-41d4-a716-446655440000"}
	assertValid(t, token)
	if got := wayforpay.FieldsJSON(token); got != `{"recToken":"550e8400-e29b-41d4-a716-446655440000"}` {
		t.Errorf("fields = %s", got)
	}
}

func TestCurrencyRatesCreatesCorrectly(t *testing.T) {
	assertValid(t, wayforpay.Rates{Date: 1519115604, ByCurrency: map[string]float64{"USD": 26.45, "EUR": 29.76}})
	assertValid(t, wayforpay.Rates{Date: 1519115604})
	assertValid(t, wayforpay.Rates{Date: 1519115604, ByCurrency: map[string]float64{"USD": 0}})
}

func TestDomainValidationErrorsMatchFixtures(t *testing.T) {
	long := func(n int) string { return strings.Repeat("A", n) }
	cases := []struct {
		name    string
		v       interface{ Validate() error }
		message string
	}{
		{"product rejects empty name", wayforpay.Product{Price: 100, Count: 1}, "Product name cannot be empty"},
		{"product name is too long", wayforpay.Product{Name: long(256), Count: 1}, "Product name is too long (max 255 characters)"},
		{"product rejects negative price", wayforpay.Product{Name: "Item", Price: -10, Count: 1}, "Product price cannot be negative"},
		{"product rejects zero count", wayforpay.Product{Name: "Item", Price: 100}, "Product count must be at least 1"},
		{"client rejects invalid email", wayforpay.Client{Email: "not-an-email"}, "Invalid email format"},
		{"client rejects invalid phone", wayforpay.Client{Phone: "abc"}, "Invalid phone format"},
		{"client rejects invalid country code", wayforpay.Client{Country: "Ukraine"}, "Country must be a 2-3 letter ISO code"},
		{"client first name too long", wayforpay.Client{FirstName: long(101)}, "First name is too long (max 100 characters)"},
		{"transaction rejects empty order reference", tx(func(t *wayforpay.Transaction) { t.OrderReference = "" }), "Order reference cannot be empty"},
		{"transaction order reference exceeding 64 chars", tx(func(t *wayforpay.Transaction) { t.OrderReference = long(65) }), "Order reference must not exceed 64 characters"},
		{"transaction rejects zero amount", tx(func(t *wayforpay.Transaction) { t.Amount = 0 }), "Amount must be greater than 0"},
		{"transaction rejects negative amount", tx(func(t *wayforpay.Transaction) { t.Amount = -50 }), "Amount must be greater than 0"},
		{"transaction rejects invalid currency", tx(func(t *wayforpay.Transaction) { t.Currency = "INVALID" }), "Invalid currency. Supported: UAH, USD, EUR, PLN, GBP"},
		{"transaction rejects invalid order date", tx(func(t *wayforpay.Transaction) { t.OrderDate = -1 }), "Order date must be a valid Unix timestamp"},
		{"transaction negative order timeout", tx(func(t *wayforpay.Transaction) { t.OrderTimeout = -1 }), "Order timeout must be greater than 0"},
		{"transaction negative regular count", tx(func(t *wayforpay.Transaction) { t.RegularCount = -1 }), "Regular count must be at least 1"},
		{"transaction rejects holdTimeout below minimum", tx(func(t *wayforpay.Transaction) { t.HoldTimeout = 59 }), "Hold timeout must be between 60 and 1728000"},
		{"transaction rejects holdTimeout above maximum", tx(func(t *wayforpay.Transaction) { t.HoldTimeout = 1728001 }), "Hold timeout must be between 60 and 1728000"},
		{"transaction validates its products", tx(func(t *wayforpay.Transaction) { t.Products = []wayforpay.Product{{Name: "x"}} }), "Product count must be at least 1"},
		{"transaction validates its client", tx(func(t *wayforpay.Transaction) { t.Client = &wayforpay.Client{Phone: "abc"} }), "Invalid phone format"},
		{"card rejects invalid card number (too short)", wayforpay.Card{Number: "411111111111", ExpMonth: "12", ExpYear: "25", CVV: "123"}, "Card number must be between 13 and 19 digits"},
		{"card rejects invalid card number (luhn check)", wayforpay.Card{Number: "4111111111111112", ExpMonth: "12", ExpYear: "25", CVV: "123"}, "Invalid card number (Luhn check failed)"},
		{"card rejects invalid expiration month", wayforpay.Card{Number: visa, ExpMonth: "13", ExpYear: "25", CVV: "123"}, "Expiration month must be between 01 and 12"},
		{"card rejects invalid expiration year format", wayforpay.Card{Number: visa, ExpMonth: "12", ExpYear: "2025", CVV: "123"}, "Expiration year must be 2 digits"},
		{"card rejects invalid CVV", wayforpay.Card{Number: visa, ExpMonth: "12", ExpYear: "25", CVV: "12"}, "CVV must be 3 or 4 digits"},
		{"card holder name too long", wayforpay.Card{Number: visa, ExpMonth: "12", ExpYear: "25", CVV: "123", Holder: long(101)}, "Card holder name is too long"},
		{"card token rejects empty string", wayforpay.CardToken{}, "Card token cannot be empty"},
		{"card token rejects whitespace-only string", wayforpay.CardToken{RecToken: "   "}, "Card token cannot be empty"},
		{"card token rejects token exceeding max length", wayforpay.CardToken{RecToken: strings.Repeat("a", 256)}, "Card token cannot exceed 255 characters"},
		{"card token rejects invalid characters", wayforpay.CardToken{RecToken: "tok en/with spaces?"}, "Card token contains invalid characters"},
		{"card token rejects a trailing newline", wayforpay.CardToken{RecToken: "abc\n"}, "Card token contains invalid characters"},
		{"rates rejects zero ratesDate", wayforpay.Rates{}, "Rates date must be a positive unix timestamp"},
		{"rates rejects negative ratesDate", wayforpay.Rates{Date: -1}, "Rates date must be a positive unix timestamp"},
		{"rates rejects lowercase currency key", wayforpay.Rates{Date: 1, ByCurrency: map[string]float64{"usd": 26.45}}, "Currency rate key must be a 3-letter uppercase code"},
		{"rates rejects a 2-letter currency key", wayforpay.Rates{Date: 1, ByCurrency: map[string]float64{"US": 26.45}}, "Currency rate key must be a 3-letter uppercase code"},
		{"rates rejects an infinite rate value", wayforpay.Rates{Date: 1, ByCurrency: map[string]float64{"USD": math.Inf(1)}}, "Currency rate value must be a finite non-negative float"},
		{"rates rejects a negative infinite rate value", wayforpay.Rates{Date: 1, ByCurrency: map[string]float64{"USD": math.Inf(-1)}}, "Currency rate value must be a finite non-negative float"},
		{"rates rejects a NAN rate value", wayforpay.Rates{Date: 1, ByCurrency: map[string]float64{"USD": math.NaN()}}, "Currency rate value must be a finite non-negative float"},
		{"rates rejects a negative rate value", wayforpay.Rates{Date: 1, ByCurrency: map[string]float64{"USD": -1}}, "Currency rate value must be a finite non-negative float"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertArgumentError(t, tc.v.Validate(), tc.message)
		})
	}
}

func TestNonFiniteAmountsAreRejected(t *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		assertArgumentError(t, tx(func(t *wayforpay.Transaction) { t.Amount = bad }).Validate(), "Amount must be a finite number")
		assertArgumentError(t, tx(func(t *wayforpay.Transaction) { t.RegularAmount = bad }).Validate(), "Regular amount must be a finite number")
		assertArgumentError(t, wayforpay.Product{Name: "x", Price: bad, Count: 1}.Validate(), "Product price must be a finite number")
		transfer := validTransfer()
		transfer.Amount = bad
		assertArgumentError(t, transfer.Validate(), "Amount must be a finite number")
	}
}

func TestOperationsRejectNonFiniteAmountsBeforeSending(t *testing.T) {
	client := newApp(t, fullEnv)
	fake := httpclienttest.New(client).PreventStrayRequests()
	ctx := client.Context()
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := wayforpay.Refund(ctx, "ORD-1", bad, "UAH", "c")
		assertArgumentError(t, err, "Amount must be a finite number")
		_, err = wayforpay.CancelHold(ctx, "ORD-1", bad, "UAH", "")
		assertArgumentError(t, err, "Amount must be a finite number")
		_, err = wayforpay.Settle(ctx, "ORD-1", bad, "UAH", nil)
		assertArgumentError(t, err, "Amount must be a finite number")
		_, err = wayforpay.P2PCredit(ctx, "ORD-1", bad, "UAH", "4111111111111111", "")
		assertArgumentError(t, err, "Amount must be a finite number")
	}
	if sent := fake.Sent(); len(sent) != 0 {
		t.Fatalf("sent %d requests", len(sent))
	}
}
