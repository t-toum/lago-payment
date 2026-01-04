package ldb

import (
	"errors"

	"github.com/t-toum/lago-payment/models"
)

func validateCallback(data models.LDBPaymentCallback) error {
	if data.MerchantRefNo == "" {
		return errors.New("missing merchantRefNo")
	}

	if data.Status == "" {
		return errors.New("missing paymentStatus")
	}

	// Amount may be empty for failed transactions → allowed
	return nil
}
