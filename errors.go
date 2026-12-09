package wayforpay

import (
	"errors"
	"fmt"
)

// ArgumentError reports invalid input, caught before anything is sent.
type ArgumentError struct {
	Message string
}

// Error returns the message.
func (e *ArgumentError) Error() string { return e.Message }

func argumentf(format string, a ...any) error {
	return &ArgumentError{Message: fmt.Sprintf(format, a...)}
}

// APIError reports a failed WayForPay call or a malformed webhook.
type APIError struct {
	Message string
	// Reason is the WayForPay reason code, zero when the response carried none.
	Reason ReasonCode
	// Response is the decoded response, or the HTTP status and body when the call failed.
	Response map[string]any
	Err      error
}

// Error returns the message.
func (e *APIError) Error() string { return e.Message }

// Unwrap returns the error that caused e.
func (e *APIError) Unwrap() error { return e.Err }

// ErrSignatureMismatch reports a webhook whose signature does not match.
var ErrSignatureMismatch = errors.New("Invalid webhook signature")

// UnexpectedResponseError reports a WayForPay response that is not a JSON object.
type UnexpectedResponseError struct {
	Message string
}

// Error returns the message.
func (e *UnexpectedResponseError) Error() string { return e.Message }
