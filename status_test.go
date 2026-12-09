package wayforpay_test

import (
	"testing"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func TestTransactionStatusEnumHasCorrectHelpers(t *testing.T) {
	if !wayforpay.StatusApproved.IsSuccess() || wayforpay.StatusDeclined.IsSuccess() ||
		!wayforpay.StatusApproved.IsFinal() || wayforpay.StatusPending.IsFinal() {
		t.Fatal("wrong helpers")
	}
	if !wayforpay.StatusAccept.IsSuccess() {
		t.Error("accept is not success")
	}
}

func TestTransactionStatusCanBeParsedFromString(t *testing.T) {
	if status, ok := wayforpay.ParseTransactionStatus("Approved"); !ok || status != wayforpay.StatusApproved {
		t.Errorf("got %q, %v", status, ok)
	}
}

func TestWaitingAuthCompleteIsARecognizedStatusWithHoldSemantics(t *testing.T) {
	status, ok := wayforpay.ParseTransactionStatus("WaitingAuthComplete")
	if !ok || status != wayforpay.StatusWaitingAuthComplete || !status.IsHold() || status.IsFinal() || status.IsSuccess() {
		t.Fatalf("got %q, %v", status, ok)
	}
}

func TestWaitingAmountConfirmIsAlsoAHoldStatus(t *testing.T) {
	if !wayforpay.StatusWaitingConfirm.IsHold() || wayforpay.StatusWaitingConfirm != "WaitingAmountConfirm" {
		t.Fatal("WaitingAmountConfirm is not hold")
	}
}

func TestRegressionApprovedStatusRemainsFinalAndSuccessful(t *testing.T) {
	if !wayforpay.StatusApproved.IsFinal() || !wayforpay.StatusApproved.IsSuccess() {
		t.Fatal("approved must be final and successful")
	}
}

func TestNonHoldStatusesAreNotReportedAsHold(t *testing.T) {
	if wayforpay.StatusDeclined.IsHold() || wayforpay.StatusApproved.IsHold() {
		t.Fatal("non-hold reported as hold")
	}
}

func TestPartnerStatusEnumHasCorrectValues(t *testing.T) {
	if wayforpay.PartnerNew != "New" || wayforpay.PartnerActive != "Active" || wayforpay.PartnerBlocked != "Blocked" {
		t.Fatal("wrong partner statuses")
	}
}

func TestPartnerStatusCanBeCreatedFromString(t *testing.T) {
	for _, want := range []wayforpay.PartnerStatus{wayforpay.PartnerNew, wayforpay.PartnerActive, wayforpay.PartnerBlocked} {
		if got, ok := wayforpay.ParsePartnerStatus(string(want)); !ok || got != want {
			t.Errorf("ParsePartnerStatus(%q) = %q, %v", want, got, ok)
		}
	}
}

func TestPartnerStatusTryFromReturnsNullForUnknownValue(t *testing.T) {
	if _, ok := wayforpay.ParsePartnerStatus("Unknown"); ok {
		t.Fatal("Unknown accepted")
	}
}

func TestCompensationTypeEnumHasCorrectValues(t *testing.T) {
	if wayforpay.CompensationTypeCard != "card" || wayforpay.CompensationTypeAccount != "account" {
		t.Fatal("wrong compensation types")
	}
}

func TestCompensationTypeCanBeCreatedFromString(t *testing.T) {
	for _, want := range []wayforpay.CompensationType{wayforpay.CompensationTypeCard, wayforpay.CompensationTypeAccount} {
		if got, ok := wayforpay.ParseCompensationType(string(want)); !ok || got != want {
			t.Errorf("ParseCompensationType(%q) = %q, %v", want, got, ok)
		}
	}
}

func TestCompensationTypeTryFromReturnsNullForUnknownValue(t *testing.T) {
	if _, ok := wayforpay.ParseCompensationType("crypto"); ok {
		t.Fatal("crypto accepted")
	}
}
