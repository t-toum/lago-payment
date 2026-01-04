package errors

import "errors"

var (
	ErrInvalidResponse       = errors.New("invalid provider response")
	ErrInvalidPaymentRequest = errors.New("invalid payment request")
)
