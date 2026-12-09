package wayforpay_test

import (
	"strings"
	"testing"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

const iban = "UA213223130000026007233566001"

func validTransfer() wayforpay.AccountTransfer {
	return wayforpay.AccountTransfer{OrderReference: "ORD123", Amount: 1000, Currency: "UAH", IBAN: iban, OKPO: "12345678", AccountName: "Receiver"}
}

func TestCompensationCardFields(t *testing.T) {
	full := wayforpay.CompensationCard{Number: visa, ExpMonth: "12", ExpYear: "25", CVV: "123", Holder: "John Doe"}
	assertValid(t, full)
	if got, want := wayforpay.FieldsJSON(full), `{"compensationCardNumber":"4111111111111111","compensationCardExpMonth":"12","compensationCardExpYear":"25","compensationCardCvv":"123","compensationCardHolder":"John Doe"}`; got != want {
		t.Errorf("full = %s", got)
	}
	only := wayforpay.CompensationCard{Number: "4111-1111-1111-1111"}
	assertValid(t, only)
	if got := wayforpay.FieldsJSON(only); got != `{"compensationCardNumber":"4111111111111111"}` {
		t.Errorf("only number = %s", got)
	}
}

func TestCompensationAccountFields(t *testing.T) {
	account := wayforpay.CompensationAccount{IBAN: iban, OKPO: "12345678", Name: "Test Company", MFO: "305299"}
	assertValid(t, account)
	if got, want := wayforpay.FieldsJSON(account), `{"compensationAccountIban":"UA213223130000026007233566001","compensationAccountMfo":"305299","compensationAccountOkpo":"12345678","compensationAccountName":"Test Company"}`; got != want {
		t.Errorf("fields = %s", got)
	}
	noMFO := wayforpay.CompensationAccount{IBAN: iban, OKPO: "12345678", Name: "Test"}
	if got := wayforpay.FieldsJSON(noMFO); strings.Contains(got, "compensationAccountMfo") {
		t.Errorf("fields = %s", got)
	}
	for _, okpo := range []string{"12345678", "1234567890", "12345678901234"} {
		assertValid(t, wayforpay.CompensationAccount{IBAN: iban, OKPO: okpo, Name: "Test"})
	}
	assertValid(t, wayforpay.CompensationAccount{IBAN: "ua21 3223 1300 0002 6007 2335 6600 1", OKPO: "12345678", Name: "Test"})
}

func TestPartnerAndMerchantFieldsMergeCompensations(t *testing.T) {
	card := &wayforpay.CompensationCard{Number: visa}
	account := &wayforpay.CompensationAccount{IBAN: iban, OKPO: "12345678", Name: "Test"}
	partner := wayforpay.Partner{PartnerCode: "P001", Site: "https://example.com", Phone: "+380501234567", Email: "test@example.com",
		Description: "A description", CompensationCard: card, CompensationAccount: account, CompensationCardToken: "token123"}
	assertValid(t, partner)
	want := `{"partnerCode":"P001","site":"https:\/\/example.com","phone":"+380501234567","email":"test@example.com","description":"A description","compensationCardToken":"token123","compensationCardNumber":"4111111111111111","compensationAccountIban":"UA213223130000026007233566001","compensationAccountOkpo":"12345678","compensationAccountName":"Test"}`
	if got := wayforpay.FieldsJSON(partner); got != want {
		t.Errorf("partner = %s", got)
	}

	merchant := wayforpay.Merchant{Site: "https://shop.com", Phone: "+380501234567", Email: "shop@example.com", CompensationAccount: account}
	assertValid(t, merchant)
	if got := wayforpay.FieldsJSON(merchant); !strings.HasPrefix(got, `{"site":"https:\/\/shop.com"`) || !strings.Contains(got, `"compensationAccountIban":"UA21`) {
		t.Errorf("merchant = %s", got)
	}
}

func TestAccountTransferFields(t *testing.T) {
	transfer := validTransfer()
	assertValid(t, transfer)
	if got, want := wayforpay.FieldsJSON(transfer), `{"orderReference":"ORD123","amount":1000,"currency":"UAH","iban":"UA213223130000026007233566001","okpo":"12345678","accountName":"Receiver"}`; got != want {
		t.Errorf("fields = %s", got)
	}
	transfer.Description = "Test payment"
	transfer.ServiceURL = "https://callback.com/webhook"
	transfer.RecipientEmail = "recipient@example.com"
	assertValid(t, transfer)
	if got := wayforpay.FieldsJSON(transfer); !strings.Contains(got, `"description":"Test payment","serviceUrl":"https:\/\/callback.com\/webhook"`) {
		t.Errorf("fields = %s", got)
	}
}

func TestMmsDomainValidationErrorsMatchFixtures(t *testing.T) {
	withTransfer := func(m func(*wayforpay.AccountTransfer)) wayforpay.AccountTransfer {
		tr := validTransfer()
		m(&tr)
		return tr
	}
	partner := func(m func(*wayforpay.Partner)) wayforpay.Partner {
		p := wayforpay.Partner{PartnerCode: "P001", Site: "https://example.com", Phone: "+380501234567", Email: "test@example.com"}
		m(&p)
		return p
	}
	merchant := func(m func(*wayforpay.Merchant)) wayforpay.Merchant {
		mr := wayforpay.Merchant{Site: "https://shop.com", Phone: "+380501234567", Email: "shop@example.com"}
		m(&mr)
		return mr
	}
	cases := []struct {
		name    string
		v       interface{ Validate() error }
		message string
	}{
		{"compensation card rejects invalid card number (too short)", wayforpay.CompensationCard{Number: "411111111111"}, "Card number must be between 13 and 19 digits"},
		{"compensation card rejects failed luhn check", wayforpay.CompensationCard{Number: "4111111111111112"}, "Invalid card number (Luhn check failed)"},
		{"compensation card rejects invalid expiration month", wayforpay.CompensationCard{Number: visa, ExpMonth: "13"}, "Expiration month must be between 01 and 12"},
		{"compensation card rejects invalid expiration year", wayforpay.CompensationCard{Number: visa, ExpMonth: "12", ExpYear: "2025"}, "Expiration year must be 2 digits"},
		{"compensation card rejects invalid cvv", wayforpay.CompensationCard{Number: visa, ExpMonth: "12", ExpYear: "25", CVV: "12"}, "CVV must be 3 or 4 digits"},
		{"compensation card rejects too long holder name", wayforpay.CompensationCard{Number: visa, Holder: strings.Repeat("A", 101)}, "Card holder name is too long"},
		{"compensation account rejects invalid iban format", wayforpay.CompensationAccount{IBAN: "INVALID", OKPO: "12345678", Name: "Test"}, "Invalid IBAN format"},
		{"compensation account rejects invalid iban checksum", wayforpay.CompensationAccount{IBAN: "UA003223130000026007233566001", OKPO: "12345678", Name: "Test"}, "Invalid IBAN checksum"},
		{"compensation account rejects a non-ASCII letter that uppercases to ASCII", wayforpay.CompensationAccount{IBAN: "UA21ı223130000026007233566001", OKPO: "12345678", Name: "Test"}, "Invalid IBAN format"},
		{"compensation account rejects invalid okpo (wrong length)", wayforpay.CompensationAccount{IBAN: iban, OKPO: "12345", Name: "Test"}, "OKPO must be 8, 10, or 14 digits"},
		{"compensation account rejects empty name", wayforpay.CompensationAccount{IBAN: iban, OKPO: "12345678"}, "Account name cannot be empty"},
		{"compensation account rejects invalid mfo", wayforpay.CompensationAccount{IBAN: iban, OKPO: "12345678", Name: "Test", MFO: "12345"}, "MFO must be 6 digits"},
		{"partner rejects empty partner code", partner(func(p *wayforpay.Partner) { p.PartnerCode = "" }), "Partner code cannot be empty"},
		{"partner rejects invalid site url", partner(func(p *wayforpay.Partner) { p.Site = "not-a-url" }), "Site must be a valid URL"},
		{"partner rejects invalid phone", partner(func(p *wayforpay.Partner) { p.Phone = "abc" }), "Invalid phone format"},
		{"partner rejects invalid email", partner(func(p *wayforpay.Partner) { p.Email = "not-email" }), "Invalid email format"},
		{"partner validates its compensation card", partner(func(p *wayforpay.Partner) { p.CompensationCard = &wayforpay.CompensationCard{Number: "1"} }), "Card number must be between 13 and 19 digits"},
		{"merchant rejects invalid site url", merchant(func(m *wayforpay.Merchant) { m.Site = "bad-url" }), "Site must be a valid URL"},
		{"merchant rejects invalid phone", merchant(func(m *wayforpay.Merchant) { m.Phone = "abc" }), "Invalid phone format"},
		{"merchant rejects invalid email", merchant(func(m *wayforpay.Merchant) { m.Email = "bad-email" }), "Invalid email format"},
		{"merchant validates its compensation account", merchant(func(m *wayforpay.Merchant) { m.CompensationAccount = &wayforpay.CompensationAccount{IBAN: "x"} }), "Invalid IBAN format"},
		{"account transfer rejects empty order reference", withTransfer(func(t *wayforpay.AccountTransfer) { t.OrderReference = "" }), "Order reference cannot be empty"},
		{"account transfer rejects order reference exceeding 64 chars", withTransfer(func(t *wayforpay.AccountTransfer) { t.OrderReference = strings.Repeat("A", 65) }), "Order reference must not exceed 64 characters"},
		{"account transfer rejects zero amount", withTransfer(func(t *wayforpay.AccountTransfer) { t.Amount = 0 }), "Amount must be greater than 0"},
		{"account transfer rejects negative amount", withTransfer(func(t *wayforpay.AccountTransfer) { t.Amount = -100 }), "Amount must be greater than 0"},
		{"account transfer rejects non-UAH currency", withTransfer(func(t *wayforpay.AccountTransfer) { t.Currency = "USD" }), "P2P_ACCOUNT transfers only support UAH currency"},
		{"account transfer rejects invalid iban", withTransfer(func(t *wayforpay.AccountTransfer) { t.IBAN = "INVALID" }), "Invalid IBAN format"},
		{"account transfer rejects invalid okpo", withTransfer(func(t *wayforpay.AccountTransfer) { t.OKPO = "12345" }), "OKPO must be 8, 10, or 14 digits"},
		{"account transfer rejects empty account name", withTransfer(func(t *wayforpay.AccountTransfer) { t.AccountName = "" }), "Account name cannot be empty"},
		{"account transfer rejects invalid service url", withTransfer(func(t *wayforpay.AccountTransfer) { t.ServiceURL = "bad-url" }), "Service URL must be a valid URL"},
		{"account transfer rejects invalid recipient email", withTransfer(func(t *wayforpay.AccountTransfer) { t.RecipientEmail = "bad-email" }), "Invalid recipient email format"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertArgumentError(t, tc.v.Validate(), tc.message)
		})
	}
}
