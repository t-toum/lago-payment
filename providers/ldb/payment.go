package ldb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/t-toum/lago-payment/enums"
	"github.com/t-toum/lago-payment/models"
)

func (p *Provider) GenerateDeeplink(ctx context.Context, req *models.CreatePaymentRequest) (*models.PaymentResponse, error) {

	// 1️⃣ Authenticate (intrinsic)
	auth, authErr := p.authenticate(ctx)
	if authErr != nil {
		return nil, authErr
	}

	// 2️⃣ Callback URL fallback
	callbackURL := req.CallbackURL
	if callbackURL == "" {
		callbackURL = p.cfg.CallbackURL
	}

	// 3️⃣ Build LDB request payload (REAL fields)
	ldbReq := models.LDBDeeplinkRequest{
		MerchantID:   p.cfg.MerchID,
		MerchantAcct: p.cfg.MerchantAcct,
		CustomerID:   p.cfg.CustomerID,
		UrlBack:      p.cfg.AppDeepLink,
		Channel:      p.cfg.Channel,
		ReferentID:   req.ReferenceID,
		Amount:       req.Amount,
		Remark:       req.Description,
		UrlCallBack:  callbackURL,
	}

	// 4️⃣ Marshal JSON (used for body)
	rawBody, err := json.Marshal(ldbReq)
	if err != nil {
		return nil, fmt.Errorf("ldb deeplink marshal failed: %w", err)
	}

	// 5️⃣ Headers
	headers := http.Header{}
	headers.Set("Content-Type", "application/json")
	headers.Set("Authorization", "Bearer "+auth.AccessToken)

	// 6️⃣ Call LDB
	var res models.LBDDeeplinkResponse
	err = p.http.Do(
		ctx,
		http.MethodPost,
		"/v1/payment/generateLink.service",
		headers,
		bytes.NewBuffer(rawBody),
		&res,
	)
	if err != nil {
		return nil, fmt.Errorf("ldb generate deeplink failed: %w", err)
	}

	result := &models.PaymentResponse{
		Provider:      enums.ProviderLDB,
		PaymentID:     req.ReferenceID,
		ProviderRefID: req.ReferenceID,
		Amount:        req.Amount,
		DeeplinkURL:   res.Deeplink.Link,
		QRCode:        res.Deeplink.QR,
		Status:        mapLDBStatus(res.Status),
		Raw:           res,
	}
	return result, nil
}
