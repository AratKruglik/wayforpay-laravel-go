package wayforpay

import "strconv"

// ReasonCode is a WayForPay reasonCode.
type ReasonCode int

// The reason codes WayForPay documents.
const (
	ReasonOK                        ReasonCode = 1100
	ReasonDeclinedByIssuer          ReasonCode = 1101
	ReasonBadCVV2                   ReasonCode = 1102
	ReasonExpiredCard               ReasonCode = 1103
	ReasonInsufficientFunds         ReasonCode = 1104
	ReasonInvalidCard               ReasonCode = 1105
	ReasonExceedWithdrawalFrequency ReasonCode = 1106
	ReasonThreeDSFail               ReasonCode = 1108
	ReasonFormatError               ReasonCode = 1109
	ReasonTransactionNotAllowed     ReasonCode = 1114
	ReasonSystemError               ReasonCode = 1116
	ReasonDuplicateOrderReference   ReasonCode = 1118
	ReasonSignatureMismatch         ReasonCode = 1124
	ReasonMerchantDisabled          ReasonCode = 1125
	ReasonRegularOK                 ReasonCode = 4100
	ReasonRegularNotFound           ReasonCode = 4101
	ReasonRegularAlreadyActive      ReasonCode = 4102
	ReasonRegularSuspended          ReasonCode = 4103
	ReasonTransactionInProcessing   ReasonCode = 1131
	ReasonWait3DSData               ReasonCode = 5100
	ReasonWaitingAmountConfirm      ReasonCode = 5105
)

var reasonDescriptions = map[ReasonCode]string{
	ReasonOK:                        "Operation was performed without errors",
	ReasonDeclinedByIssuer:          "Refusal of the issuing Bank",
	ReasonBadCVV2:                   "Wrong CVV code",
	ReasonExpiredCard:               "The card is overdue",
	ReasonInsufficientFunds:         "Lack of assets",
	ReasonInvalidCard:               "Wrong card number or unallowable status",
	ReasonExceedWithdrawalFrequency: "Limit of operations by card exceeded",
	ReasonThreeDSFail:               "Impossible to perform 3DS transaction",
	ReasonFormatError:               "Format error",
	ReasonTransactionNotAllowed:     "Transaction not allowed",
	ReasonSystemError:               "System error",
	ReasonDuplicateOrderReference:   "Duplicate order reference",
	ReasonSignatureMismatch:         "Signature mismatch",
	ReasonMerchantDisabled:          "Merchant account disabled",
	ReasonRegularOK:                 "Regular operation successful",
	ReasonRegularNotFound:           "Subscription not found",
	ReasonRegularAlreadyActive:      "Subscription already active",
	ReasonRegularSuspended:          "Subscription suspended",
	ReasonTransactionInProcessing:   "Transaction is in processing",
	ReasonWait3DSData:               "Waiting for 3DS authentication data",
	ReasonWaitingAmountConfirm:      "Waiting for amount confirmation (hold)",
}

// ParseReasonCode returns the documented reason code with this value; ok is false for any other.
func ParseReasonCode(code int64) (reason ReasonCode, ok bool) {
	reason = ReasonCode(code)
	if int64(reason) != code {
		return 0, false
	}
	_, ok = reasonDescriptions[reason]
	if !ok {
		return 0, false
	}
	return reason, true
}

// IsSuccess reports whether the operation succeeded.
func (c ReasonCode) IsSuccess() bool {
	return c == ReasonOK || c == ReasonRegularOK
}

// IsPending reports whether the operation is still in progress, such as a hold awaiting confirmation.
func (c ReasonCode) IsPending() bool {
	return c == ReasonTransactionInProcessing || c == ReasonWait3DSData || c == ReasonWaitingAmountConfirm
}

// Description returns WayForPay's description of the code, or "" for an undocumented one.
func (c ReasonCode) Description() string {
	return reasonDescriptions[c]
}

// String returns the code's decimal value.
func (c ReasonCode) String() string {
	return strconv.Itoa(int(c))
}
