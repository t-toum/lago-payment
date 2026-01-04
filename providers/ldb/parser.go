package ldb

import (
	"strings"

	"github.com/t-toum/lago-payment/enums"
	"github.com/t-toum/lago-payment/models"
)

func parseCallback(data models.LDBPaymentCallback) models.Callback {
	return models.Callback{
		Provider:    enums.ProviderLDB,
		ReferenceID: data.MerchantRefNo,
		Status:      mapLDBStatus(data.Status),
		Amount:      data.Data.Amount,
		RawPayload:  data,
	}
}

func mapLDBStatus(status string) enums.PaymentStatus {
	switch strings.TrimSpace(status) {
	case "SUCCESS", "00":
		return enums.StatusSuccess
	case "FAILED", "05":
		return enums.StatusFailed
	case "PENDING", "01":
		return enums.StatusPending
	default:
		return enums.StatusPending
	}
}
