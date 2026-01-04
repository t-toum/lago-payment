package lago_payment

import (
	"github.com/t-toum/lago-payment/config"
	"github.com/t-toum/lago-payment/providers/ldb"
	"github.com/t-toum/lago-payment/router"
)

// SDK is the public entry for lago-payment
type SDK struct {
	router *router.PaymentRouter
}

func New(cfg config.Config) (*SDK, error) {
	var providers []router.PaymentProvider
	if cfg.LDB != nil {
		ldbProvider, err := ldb.New(cfg.LDB)
		if err != nil {
			return nil, err
		}
		providers = append(providers, ldbProvider)
	}

	r := router.NewPaymentRouter(providers...)
	return &SDK{
		router: r,
	}, nil
}
