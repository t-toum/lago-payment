package ldb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type authResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
	JTI         string `json:"jti"`
}

func (p *Provider) authenticate(ctx context.Context) (*authResponse, error) {
	// Build endpoint safely
	path := "/v1/authService/token"

	// Form-encoded body (MANDATORY for LDB)
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", p.cfg.CustomerID)
	form.Set("client_secret", p.cfg.ClientSecret)

	headers := http.Header{}
	headers.Set("Content-Type", "application/x-www-form-urlencoded")
	headers.Set("Accept", "application/json")

	var result authResponse

	err := p.http.Do(
		ctx,
		http.MethodPost,
		path,
		headers,
		strings.NewReader(form.Encode()), // 🔥 IMPORTANT
		&result,
	)
	if err != nil {
		return nil, fmt.Errorf("ldb authentication request failed: %w", err)
	}
	return &result, nil
}
