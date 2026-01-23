// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

// Package porkbun provides a client for the Porkbun DNS API.
//
// # Authentication
//
// Create a client with your API credentials from https://porkbun.com/account/api:
//
//	client := porkbun.NewClient("pk1_xxx", "sk1_xxx")
//
// Or load credentials from environment variables:
//
//	client, err := porkbun.NewClientFromEnv()
//
// # Usage
//
// Test connectivity and get your IP:
//
//	resp, err := client.Ping(ctx)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Your IP: %s\n", resp.YourIP)
//
// Manage DNS records:
//
//	records, err := client.DNS.List(ctx, "example.com")
//
// # Error Handling
//
// All errors can be inspected using errors.Is and errors.As:
//
//	_, err := client.DNS.Get(ctx, "example.com", "invalid-id")
//	if errors.Is(err, porkbun.ErrNotFound) {
//	    // Handle not found
//	}
//
//	var apiErr *porkbun.Error
//	if errors.As(err, &apiErr) {
//	    fmt.Printf("API error: %s (HTTP %d)\n", apiErr.Message, apiErr.StatusCode)
//	}
package porkbun

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	// DefaultBaseURL is the default Porkbun API endpoint.
	DefaultBaseURL = "https://api.porkbun.com/api/json/v3"

	// DefaultTimeout is the default HTTP request timeout.
	DefaultTimeout = 30 * time.Second

	// DefaultMaxRetries is the default number of retry attempts.
	DefaultMaxRetries = 3

	// DefaultRetryDelay is the initial delay between retries.
	DefaultRetryDelay = 1 * time.Second

	// DefaultRetryBackoff is the multiplier for exponential backoff.
	DefaultRetryBackoff = 2.0

	// Version is the library version, used in the User-Agent header.
	Version = "0.1.0"
)

// Environment variable names for credentials.
const (
	EnvAPIKey    = "PORKBUN_API_KEY"
	EnvSecretKey = "PORKBUN_SECRET_KEY"
)

// Client manages communication with the Porkbun API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	secretKey  string

	maxRetries   int
	retryDelay   time.Duration
	retryBackoff float64

	// DNS provides access to DNS record operations.
	DNS *DNSService

	// DNSSEC provides access to DNSSEC operations.
	DNSSEC *DNSSECService

	// Domains provides access to domain operations.
	Domains *DomainsService

	// SSL provides access to SSL certificate operations.
	SSL *SSLService
}

// NewClient creates a new Porkbun API client.
//
// The apiKey and secretKey are required. Get them from https://porkbun.com/account/api
//
// Use functional options to customize the client:
//
//	client := porkbun.NewClient(apiKey, secretKey,
//	    porkbun.WithTimeout(60*time.Second),
//	    porkbun.WithRetry(5, 2*time.Second, 2.0),
//	)
func NewClient(apiKey, secretKey string, opts ...Option) *Client {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	httpClient := cfg.httpClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: cfg.timeout,
		}
	}

	c := &Client{
		httpClient:   httpClient,
		baseURL:      cfg.baseURL,
		apiKey:       apiKey,
		secretKey:    secretKey,
		maxRetries:   cfg.maxRetries,
		retryDelay:   cfg.retryDelay,
		retryBackoff: cfg.retryBackoff,
	}

	c.DNS = &DNSService{client: c}
	c.DNSSEC = &DNSSECService{client: c}
	c.Domains = &DomainsService{client: c}
	c.SSL = &SSLService{client: c}

	return c
}

// NewClientFromEnv creates a new client using environment variables.
//
// Required environment variables:
//   - PORKBUN_API_KEY: Your Porkbun API key
//   - PORKBUN_SECRET_KEY: Your Porkbun secret key
//
// Returns an error if either variable is not set.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	apiKey := os.Getenv(EnvAPIKey)
	secretKey := os.Getenv(EnvSecretKey)

	if apiKey == "" {
		return nil, fmt.Errorf("porkbun: %s environment variable not set", EnvAPIKey)
	}
	if secretKey == "" {
		return nil, fmt.Errorf("porkbun: %s environment variable not set", EnvSecretKey)
	}

	return NewClient(apiKey, secretKey, opts...), nil
}

// Ping tests API connectivity and authentication.
// Returns your public IP address as seen by Porkbun.
func (c *Client) Ping(ctx context.Context) (*PingResponse, error) {
	var resp struct {
		apiResponse
		YourIP string `json:"yourIp"`
	}

	if err := c.do(ctx, "/ping", nil, &resp); err != nil {
		return nil, err
	}

	return &PingResponse{YourIP: resp.YourIP}, nil
}

// do executes an authenticated POST request to the Porkbun API.
func (c *Client) do(ctx context.Context, path string, body any, result any) error {
	return c.doWithRetry(ctx, path, body, result, true)
}

// doUnauthenticated executes a POST request without credentials.
func (c *Client) doUnauthenticated(ctx context.Context, path string, body any, result any) error {
	return c.doWithRetry(ctx, path, body, result, false)
}

func (c *Client) doWithRetry(ctx context.Context, path string, body any, result any, authenticated bool) error {
	var lastErr error
	delay := c.retryDelay

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		err := c.doOnce(ctx, path, body, result, authenticated)
		if err == nil {
			return nil
		}

		// Don't retry on client errors (4xx) except for specific cases
		if isNonRetryableError(err) {
			return err
		}

		lastErr = err

		if attempt < c.maxRetries {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				delay = time.Duration(float64(delay) * c.retryBackoff)
			}
		}
	}

	return fmt.Errorf("request failed after %d attempts: %w", c.maxRetries+1, lastErr)
}

func (c *Client) doOnce(ctx context.Context, path string, body any, result any, authenticated bool) error {
	reqBody := make(map[string]any)

	if authenticated {
		reqBody["apikey"] = c.apiKey
		reqBody["secretapikey"] = c.secretKey
	}

	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}

		var bodyMap map[string]any
		if err := json.Unmarshal(bodyBytes, &bodyMap); err != nil {
			return fmt.Errorf("unmarshal request body: %w", err)
		}

		for k, v := range bodyMap {
			reqBody[k] = v
		}
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", fmt.Sprintf("porkbun-go/%s", Version))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	// Parse base response to check status
	var baseResp apiResponse
	if err := json.Unmarshal(respBody, &baseResp); err != nil {
		return &Error{
			Message:    fmt.Sprintf("invalid JSON response: %s", string(respBody[:min(200, len(respBody))])),
			StatusCode: resp.StatusCode,
		}
	}

	// Check HTTP status and API status
	if err := c.checkResponse(resp.StatusCode, &baseResp); err != nil {
		return err
	}

	// Unmarshal full response
	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
	}

	return nil
}

func (c *Client) checkResponse(statusCode int, resp *apiResponse) error {
	baseErr := &Error{
		Status:     resp.Status,
		Message:    resp.Message,
		StatusCode: statusCode,
	}

	// Handle HTTP errors
	switch statusCode {
	case http.StatusUnauthorized:
		return &AuthenticationError{Err: baseErr}
	case http.StatusForbidden:
		return &AuthenticationError{Err: baseErr}
	case http.StatusNotFound:
		return &NotFoundError{Err: baseErr}
	case http.StatusTooManyRequests:
		return &RateLimitError{Err: baseErr}
	}

	// Handle API-level errors
	if !resp.isSuccess() {
		msg := resp.Message
		if msg == "" {
			msg = "unknown error"
		}
		baseErr.Message = msg

		// Try to classify by message content
		switch {
		case containsAny(msg, "invalid api key", "authentication", "Invalid API key"):
			return &AuthenticationError{Err: baseErr}
		case containsAny(msg, "not found", "does not exist", "Invalid domain"):
			return &NotFoundError{Err: baseErr}
		}

		return baseErr
	}

	return nil
}

func isNonRetryableError(err error) bool {
	var authErr *AuthenticationError
	var notFoundErr *NotFoundError
	var rateLimitErr *RateLimitError
	var validationErr *ValidationError

	return err != nil && (
	// Client errors should not be retried
	(func() bool {
		var e *Error
		if ok := (err != nil) && (func() bool {
			for inner := err; inner != nil; inner = unwrapError(inner) {
				if typed, ok := inner.(*Error); ok {
					e = typed
					return true
				}
			}
			return false
		})(); ok {
			return e.StatusCode >= 400 && e.StatusCode < 500
		}
		return false
	})() ||
		// Specific error types that should not be retried
		isErrorType(err, &authErr) ||
		isErrorType(err, &notFoundErr) ||
		isErrorType(err, &rateLimitErr) ||
		isErrorType(err, &validationErr))
}

func unwrapError(err error) error {
	if u, ok := err.(interface{ Unwrap() error }); ok {
		return u.Unwrap()
	}
	return nil
}

func isErrorType[T any](err error, target *T) bool {
	for e := err; e != nil; e = unwrapError(e) {
		if _, ok := e.(T); ok {
			return true
		}
	}
	return false
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if len(s) >= len(sub) {
			for i := 0; i <= len(s)-len(sub); i++ {
				match := true
				for j := 0; j < len(sub); j++ {
					sc := s[i+j]
					subc := sub[j]
					// Case-insensitive comparison
					if sc != subc && sc != subc+32 && sc != subc-32 {
						match = false
						break
					}
				}
				if match {
					return true
				}
			}
		}
	}
	return false
}

// Service stubs - implementations in separate files

// DNSService handles DNS record operations.
type DNSService struct {
	client *Client
}

// DNSSECService handles DNSSEC operations.
type DNSSECService struct {
	client *Client
}

// DomainsService handles domain operations.
type DomainsService struct {
	client *Client
}

// SSLService handles SSL certificate operations.
type SSLService struct {
	client *Client
}
