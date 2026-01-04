package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

var (
	ErrRequestFailed   = errors.New("http client: request failed")
	ErrInvalidResponse = errors.New("http client: invalid response")
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	headers    http.Header
}

type Option func(*Client)

func New(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL: baseURL,
		headers: make(http.Header),
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				DialContext: (&net.Dialer{
					Timeout:   5 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				MaxIdleConns:          100,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   5 * time.Second,
				ExpectContinueTimeout: 1 * time.Second,
			},
		},
	}

	for _, opt := range opts {
		opt(c)
	}
	return c
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

func WithHeaders(key, value string) Option {
	return func(c *Client) {
		c.headers.Set(key, value)
	}
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

func (c *Client) Do(
	ctx context.Context,
	method string,
	path string,
	headers http.Header,
	body interface{},
	out interface{},
) error {
	var bodyReader io.Reader

	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body failed: %w", err)
		}
		bodyReader = bytes.NewBuffer(b)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		c.baseURL+path,
		bodyReader,
	)

	if err != nil {
		return fmt.Errorf("create request failed: %w", err)
	}

	// default headers
	for k, v := range c.headers {
		req.Header[k] = v
	}

	// request headers
	for k, v := range headers {
		req.Header[k] = v
	}

	if body != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}

	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response failed: %w", err)
	}

	// HTTP-level validation
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf(
			"%w: status=%d body=%s",
			ErrInvalidResponse,
			resp.StatusCode,
			string(respBody),
		)
	}

	// allow empty body (some banks return 200 with no content)
	if len(respBody) == 0 || out == nil {
		return nil
	}

	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf(
			"decode response failed: %w, body=%s",
			err,
			string(respBody),
		)
	}
	return nil
}
