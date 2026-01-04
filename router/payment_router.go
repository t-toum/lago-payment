package router

import (
	"context"
	"fmt"

	"github.com/t-toum/lago-payment/enums"
	"github.com/t-toum/lago-payment/errors"
	"github.com/t-toum/lago-payment/models"
)

type PaymentProvider interface {
	Provider() enums.Provider
	CreatePayment(
		ctx context.Context,
		req *models.CreatePaymentRequest,
	) (*models.PaymentResponse, error)
}

// PaymentRouter selects the correct provider at runtime
type PaymentRouter struct {
	providers map[enums.Provider]PaymentProvider
}

// NewPaymentRouter initializes the router with providers
func NewPaymentRouter(providers ...PaymentProvider) *PaymentRouter {
	m := make(map[enums.Provider]PaymentProvider)
	for _, p := range providers {
		m[p.Provider()] = p
	}

	return &PaymentRouter{
		providers: m,
	}
}

// CreatePayment routes the request to the correct provider
func (r *PaymentRouter) CreatePayment(
	ctx context.Context,
	req *models.CreatePaymentRequest,
) (*models.PaymentResponse, error) {

	if req == nil {
		return nil, errors.ErrInvalidPaymentRequest
	}

	provider, ok := r.providers[req.Provider]
	if !ok {
		return nil, errors.ErrUnsupportedProvider(req.Provider)
	}

	resp, err := provider.CreatePayment(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("%s payment failed: %w", req.Provider, err)
	}

	return resp, nil
}
