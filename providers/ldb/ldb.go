package ldb

import (
	"context"

	"github.com/t-toum/lago-payment/client"
	"github.com/t-toum/lago-payment/config"
	"github.com/t-toum/lago-payment/enums"
	"github.com/t-toum/lago-payment/models"
)

type Provider struct {
	http *client.Client
	cfg  *config.LDBConfig
}

func New(cfg *config.LDBConfig, opts ...client.Option) (*Provider, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Provider{
		http: client.New(cfg.URLPayment, opts...),
		cfg:  cfg,
	}, nil
}

// Provider returns the provider type (required by router)
func (p *Provider) Provider() enums.Provider {
	return enums.ProviderLDB
}

func (p *Provider) CreatePayment(
	ctx context.Context,
	req *models.CreatePaymentRequest,
) (*models.PaymentResponse, error) {
	return p.GenerateDeeplink(ctx, req)
}
