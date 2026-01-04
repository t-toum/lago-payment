package models

import (
	"errors"

	"github.com/t-toum/lago-payment/enums"
)

type CreatePaymentRequest struct {
	Provider    enums.Provider
	Amount      float64
	Description string
	ReferenceID string
	CallbackURL string
}

func (r CreatePaymentRequest) Validate() error {
	if r.Provider == "" {
		return errors.New("provider is required")
	}
	if r.Amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if r.ReferenceID == "" {
		return errors.New("referenceID is required")
	}
	return nil
}

type PaymentResponse struct {
	// Core identifiers
	Provider      enums.Provider `json:"provider"`
	PaymentID     string         `json:"payment_id"`      // internal ID
	ProviderRefID string         `json:"provider_ref_id"` // bank reference

	// Payment data
	Amount float64 `json:"amount"`

	// Access methods
	DeeplinkURL string `json:"deeplink_url,omitempty"`
	QRCode      string `json:"qr_code,omitempty"`

	// Status
	Status enums.PaymentStatus `json:"status"`

	// Raw provider payload (optional, for debugging / audit)
	Raw any `json:"raw,omitempty"`
}
