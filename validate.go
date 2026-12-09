package wayforpay

import (
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/AratKruglik/wayforpay-laravel-go/internal/wire"
)

// The patterns accept one trailing "\n" (\n?\z), as WayForPay's reference validation does; \s is spelled out because Go's lacks \v.
var (
	monthPattern       = regexp.MustCompile(`^(?:0[1-9]|1[0-2])\n?\z`)
	yearPattern        = regexp.MustCompile(`^\d{2}\n?\z`)
	cvvPattern         = regexp.MustCompile(`^\d{3,4}\n?\z`)
	phonePattern       = regexp.MustCompile(`^\+?[\d\t\n\v\f\r \-()]{6,20}\n?\z`)
	countryPattern     = regexp.MustCompile(`^[A-Z]{2,3}\n?\z`)
	ibanPattern        = regexp.MustCompile(`^[A-Z]{2}\d{2}[A-Z0-9]{4,30}\n?\z`)
	okpoPattern        = regexp.MustCompile(`^\d{8}\n?\z|^\d{10}\n?\z|^\d{14}\n?\z`)
	mfoPattern         = regexp.MustCompile(`^\d{6}\n?\z`)
	cardTokenPattern   = regexp.MustCompile(`^[A-Za-z0-9._:\-]+\z`)
	currencyKeyPattern = regexp.MustCompile(`^[A-Z]{3}\z`)
)

var validCurrencies = []string{"UAH", "USD", "EUR", "PLN", "GBP"}

// isBlank reports whether s holds only " \t\n\r\0\x0B".
func isBlank(s string) bool {
	return strings.Trim(s, " \t\n\r\x00\x0B") == ""
}

func validateOrderReference(orderReference string) error {
	if isBlank(orderReference) {
		return argumentf("Order reference cannot be empty")
	}
	if len(orderReference) > 64 {
		return argumentf("Order reference must not exceed 64 characters")
	}
	return nil
}

func validateCurrency(currency string) error {
	if !slices.Contains(validCurrencies, currency) {
		return argumentf("Invalid currency. Supported: %s", strings.Join(validCurrencies, ", "))
	}
	return nil
}

func validateFinite(value float64, field string) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return argumentf("%s must be a finite number", field)
	}
	return nil
}

func validatePhone(phone string) error {
	if !phonePattern.MatchString(phone) {
		return argumentf("Invalid phone format")
	}
	return nil
}

func validateEmail(email string) error {
	if !wire.ValidateEmail(email) {
		return argumentf("Invalid email format")
	}
	return nil
}

func validateURL(url, field string) error {
	if !wire.ValidateURL(url) {
		return argumentf("%s must be a valid URL", field)
	}
	return nil
}

func validateCardNumber(clean string) error {
	if len(clean) < 13 || len(clean) > 19 {
		return argumentf("Card number must be between 13 and 19 digits")
	}
	if !isValidLuhn(clean) {
		return argumentf("Invalid card number (Luhn check failed)")
	}
	return nil
}

func isValidLuhn(number string) bool {
	sum, even := 0, false
	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0')
		if even {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		even = !even
	}
	return sum%10 == 0
}

func validateExpMonth(month string) error {
	if !monthPattern.MatchString(month) {
		return argumentf("Expiration month must be between 01 and 12")
	}
	return nil
}

func validateExpYear(year string) error {
	if !yearPattern.MatchString(year) {
		return argumentf("Expiration year must be 2 digits")
	}
	return nil
}

func validateCVV(cvv string) error {
	if !cvvPattern.MatchString(cvv) {
		return argumentf("CVV must be 3 or 4 digits")
	}
	return nil
}

func validateHolder(holder string) error {
	if len(holder) > 100 {
		return argumentf("Card holder name is too long")
	}
	return nil
}

func validateIBAN(iban string) error {
	cleaned := strings.ReplaceAll(asciiUpper(iban), " ", "")
	if !ibanPattern.MatchString(cleaned) {
		return argumentf("Invalid IBAN format")
	}
	remainder := 0
	for _, c := range []byte(cleaned[4:] + cleaned[:4]) {
		switch {
		case 'A' <= c && c <= 'Z':
			n := int(c-'A') + 10
			remainder = (remainder*100 + n) % 97
		case '0' <= c && c <= '9':
			remainder = (remainder*10 + int(c-'0')) % 97
		default:
			// the trailing "\n" the pattern lets through counts as 0.
			remainder = remainder * 10 % 97
		}
	}
	if remainder != 1 {
		return argumentf("Invalid IBAN checksum")
	}
	return nil
}

// asciiUpper upper-cases ASCII letters only, independent of locale.
func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'a' <= c && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

func validateOKPO(okpo string) error {
	if !okpoPattern.MatchString(okpo) {
		return argumentf("OKPO must be 8, 10, or 14 digits")
	}
	return nil
}

func stripNonDigits(s string) string {
	b := make([]byte, 0, len(s))
	for i := range len(s) {
		if '0' <= s[i] && s[i] <= '9' {
			b = append(b, s[i])
		}
	}
	return string(b)
}

// setNonEmpty adds the pairs whose value is not "".
func setNonEmpty(a *wire.Array, pairs ...string) {
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			a.Set(pairs[i], pairs[i+1])
		}
	}
}

func maskTail(s string, visible int) string {
	if len(s) <= visible {
		return strings.Repeat("*", len(s))
	}
	return strings.Repeat("*", len(s)-visible) + s[len(s)-visible:]
}

func maskToken(token string) string {
	if len(token) <= 10 {
		return strings.Repeat("*", len(token))
	}
	return token[:6] + strings.Repeat("*", len(token)-10) + token[len(token)-4:]
}

func maskIBAN(iban string) string {
	if len(iban) <= 8 {
		return strings.Repeat("*", len(iban))
	}
	return iban[:4] + strings.Repeat("*", len(iban)-8) + iban[len(iban)-4:]
}

func maskCVV(cvv string) string {
	if cvv == "" {
		return ""
	}
	return "***"
}
