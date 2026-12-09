package wayforpay

// TransactionStatus is a WayForPay transactionStatus.
type TransactionStatus string

// The transaction statuses WayForPay documents.
const (
	StatusApproved            TransactionStatus = "Approved"
	StatusDeclined            TransactionStatus = "Declined"
	StatusInProcessing        TransactionStatus = "InProcessing"
	StatusExpired             TransactionStatus = "Expired"
	StatusPending             TransactionStatus = "Pending"
	StatusRefunded            TransactionStatus = "Refunded"
	StatusVoided              TransactionStatus = "Voided"
	StatusWaitingConfirm      TransactionStatus = "WaitingAmountConfirm"
	StatusWaitingAuthComplete TransactionStatus = "WaitingAuthComplete"
	// StatusAccept is the status a webhook acknowledgment carries.
	StatusAccept TransactionStatus = "accept"
)

// ParseTransactionStatus returns the documented status with this value; ok is false for any other.
func ParseTransactionStatus(s string) (TransactionStatus, bool) {
	switch status := TransactionStatus(s); status {
	case StatusApproved, StatusDeclined, StatusInProcessing, StatusExpired, StatusPending,
		StatusRefunded, StatusVoided, StatusWaitingConfirm, StatusWaitingAuthComplete, StatusAccept:
		return status, true
	}
	return "", false
}

// IsFinal reports whether the transaction can no longer change.
func (s TransactionStatus) IsFinal() bool {
	switch s {
	case StatusApproved, StatusDeclined, StatusExpired, StatusRefunded, StatusVoided:
		return true
	}
	return false
}

// IsSuccess reports whether the transaction succeeded.
func (s TransactionStatus) IsSuccess() bool {
	return s == StatusApproved || s == StatusRefunded || s == StatusAccept
}

// IsHold reports whether the funds are held awaiting settlement.
func (s TransactionStatus) IsHold() bool {
	return s == StatusWaitingAuthComplete || s == StatusWaitingConfirm
}

// PartnerStatus is the status of an MMS partner.
type PartnerStatus string

// The partner statuses WayForPay documents.
const (
	PartnerNew     PartnerStatus = "New"
	PartnerActive  PartnerStatus = "Active"
	PartnerBlocked PartnerStatus = "Blocked"
)

// ParsePartnerStatus returns the documented partner status with this value; ok is false for any other.
func ParsePartnerStatus(s string) (PartnerStatus, bool) {
	switch status := PartnerStatus(s); status {
	case PartnerNew, PartnerActive, PartnerBlocked:
		return status, true
	}
	return "", false
}

// CompensationType says how an MMS partner or merchant is paid out.
type CompensationType string

// The compensation types WayForPay documents.
const (
	CompensationTypeCard    CompensationType = "card"
	CompensationTypeAccount CompensationType = "account"
)

// ParseCompensationType returns the documented compensation type with this value; ok is false for any other.
func ParseCompensationType(s string) (CompensationType, bool) {
	switch kind := CompensationType(s); kind {
	case CompensationTypeCard, CompensationTypeAccount:
		return kind, true
	}
	return "", false
}
