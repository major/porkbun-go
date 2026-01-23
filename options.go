// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"net/http"
	"time"
)

// Option configures a Client. Use the With* functions to create Options.
type Option func(*clientConfig)

// clientConfig holds the configuration applied via Options.
type clientConfig struct {
	httpClient   *http.Client
	baseURL      string
	timeout      time.Duration
	maxRetries   int
	retryDelay   time.Duration
	retryBackoff float64
}

// defaultConfig returns the default client configuration.
func defaultConfig() *clientConfig {
	return &clientConfig{
		httpClient:   nil, // Will be created in NewClient if nil
		baseURL:      DefaultBaseURL,
		timeout:      DefaultTimeout,
		maxRetries:   DefaultMaxRetries,
		retryDelay:   DefaultRetryDelay,
		retryBackoff: DefaultRetryBackoff,
	}
}

// WithHTTPClient sets a custom HTTP client.
// Use this for custom transports, proxies, or testing.
//
// Example:
//
//	client := porkbun.NewClient(key, secret,
//	    porkbun.WithHTTPClient(&http.Client{
//	        Transport: customTransport,
//	    }),
//	)
func WithHTTPClient(client *http.Client) Option {
	return func(c *clientConfig) {
		c.httpClient = client
	}
}

// WithBaseURL sets a custom API base URL.
// This is primarily useful for testing against a mock server.
//
// Example:
//
//	client := porkbun.NewClient(key, secret,
//	    porkbun.WithBaseURL("http://localhost:8080/api/json/v3"),
//	)
func WithBaseURL(baseURL string) Option {
	return func(c *clientConfig) {
		c.baseURL = baseURL
	}
}

// WithTimeout sets the HTTP request timeout.
// The default is 30 seconds.
//
// Example:
//
//	client := porkbun.NewClient(key, secret,
//	    porkbun.WithTimeout(60*time.Second),
//	)
func WithTimeout(timeout time.Duration) Option {
	return func(c *clientConfig) {
		c.timeout = timeout
	}
}

// WithRetry configures the retry behavior for transient failures.
// The default is 3 retries with 1 second initial delay and 2x backoff.
//
// Retries occur on:
//   - Connection errors
//   - Timeout errors
//   - HTTP 5xx responses
//
// Retries do NOT occur on:
//   - HTTP 4xx responses (client errors)
//   - Rate limit errors (429) - these are surfaced immediately
//
// Example:
//
//	client := porkbun.NewClient(key, secret,
//	    porkbun.WithRetry(5, 2*time.Second, 2.0),
//	)
func WithRetry(maxRetries int, initialDelay time.Duration, backoffMultiplier float64) Option {
	return func(c *clientConfig) {
		c.maxRetries = maxRetries
		c.retryDelay = initialDelay
		c.retryBackoff = backoffMultiplier
	}
}
