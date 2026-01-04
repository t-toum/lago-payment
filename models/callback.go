package models

import "github.com/t-toum/lago-payment/enums"

type Callback struct {
	Provider    enums.Provider
	ReferenceID string
	Status      enums.PaymentStatus
	Amount      float64
	RawPayload  any
}
