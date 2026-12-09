package wayforpay_test

import (
	"testing"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestReasonCodeEnumHasCorrectValues(t *testing.T) {
	if wayforpay.ReasonOK != 1100 || wayforpay.ReasonDeclinedByIssuer != 1101 || wayforpay.ReasonRegularOK != 4100 {
		t.Fatal("wrong reason code values")
	}
}

func TestReasonCodeEnumHasCorrectSuccessChecks(t *testing.T) {
	if !wayforpay.ReasonOK.IsSuccess() || !wayforpay.ReasonRegularOK.IsSuccess() || wayforpay.ReasonBadCVV2.IsSuccess() {
		t.Fatal("wrong success checks")
	}
}

func TestReasonCodeEnumGivesCorrectDescription(t *testing.T) {
	if got := wayforpay.ReasonOK.Description(); got != "Operation was performed without errors" {
		t.Errorf("OK = %q", got)
	}
	if got := wayforpay.ReasonBadCVV2.Description(); got != "Wrong CVV code" {
		t.Errorf("BadCVV2 = %q", got)
	}
	if got := wayforpay.ReasonSignatureMismatch.Description(); got != "Signature mismatch" {
		t.Errorf("SignatureMismatch = %q", got)
	}
}

func TestReasonCodeDescriptionsMatchFixtures(t *testing.T) {
	want := map[int64]string{
		1100: "Operation was performed without errors",
		1101: "Refusal of the issuing Bank",
		1102: "Wrong CVV code",
		1103: "The card is overdue",
		1104: "Lack of assets",
		1105: "Wrong card number or unallowable status",
		1106: "Limit of operations by card exceeded",
		1108: "Impossible to perform 3DS transaction",
		1109: "Format error",
		1114: "Transaction not allowed",
		1116: "System error",
		1118: "Duplicate order reference",
		1124: "Signature mismatch",
		1125: "Merchant account disabled",
		4100: "Regular operation successful",
		4101: "Subscription not found",
		4102: "Subscription already active",
		4103: "Subscription suspended",
		1131: "Transaction is in processing",
		5100: "Waiting for 3DS authentication data",
		5105: "Waiting for amount confirmation (hold)",
	}
	for value, description := range want {
		code, ok := wayforpay.ParseReasonCode(value)
		if !ok || int64(code) != value || code.Description() != description {
			t.Errorf("ParseReasonCode(%d) = %v, %v, %q", value, code, ok, code.Description())
		}
	}
}

func TestReasonCodeCanBeParsedFromInteger(t *testing.T) {
	if code, ok := wayforpay.ParseReasonCode(1100); !ok || code != wayforpay.ReasonOK {
		t.Errorf("ParseReasonCode(1100) = %v, %v", code, ok)
	}
	if _, ok := wayforpay.ParseReasonCode(9999); ok {
		t.Error("ParseReasonCode(9999) accepted")
	}
}

func TestNewHoldRelatedReasonCodesArePendingAndNotSuccess(t *testing.T) {
	for _, value := range []int64{1131, 5100, 5105} {
		code, ok := wayforpay.ParseReasonCode(value)
		if !ok || code.Description() == "" || !code.IsPending() || code.IsSuccess() {
			t.Errorf("%d: ok=%v pending=%v success=%v", value, ok, code.IsPending(), code.IsSuccess())
		}
	}
	if !wayforpay.ReasonWaitingAmountConfirm.IsPending() {
		t.Error("WaitingAmountConfirm is not pending")
	}
}

func TestRegressionOKReasonCodeIsStillSuccessAndNotPending(t *testing.T) {
	if !wayforpay.ReasonOK.IsSuccess() || wayforpay.ReasonOK.IsPending() {
		t.Fatal("OK must be success and not pending")
	}
}

func TestAGenuineDeclineIsNeitherSuccessNorPending(t *testing.T) {
	if wayforpay.ReasonDeclinedByIssuer.IsSuccess() || wayforpay.ReasonDeclinedByIssuer.IsPending() {
		t.Fatal("decline must be neither")
	}
}
