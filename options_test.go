// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"net/http"
	"testing"
	"time"
)

func TestWithHTTPClient(t *testing.T) {
	t.Parallel()

	customClient := &http.Client{Timeout: 99 * time.Second}
	client := NewClient("key", "secret", WithHTTPClient(customClient))

	if client.httpClient != customClient {
		t.Error("expected custom HTTP client to be set")
	}
}

func TestWithBaseURL(t *testing.T) {
	t.Parallel()

	client := NewClient("key", "secret", WithBaseURL("https://custom.api.com"))

	if client.baseURL != "https://custom.api.com" {
		t.Errorf("expected baseURL 'https://custom.api.com', got %s", client.baseURL)
	}
}

func TestWithTimeout(t *testing.T) {
	t.Parallel()

	client := NewClient("key", "secret", WithTimeout(99*time.Second))

	if client.httpClient.Timeout != 99*time.Second {
		t.Errorf("expected timeout 99s, got %v", client.httpClient.Timeout)
	}
}

func TestWithRetry(t *testing.T) {
	t.Parallel()

	client := NewClient("key", "secret", WithRetry(5, 2*time.Second, 1.5))

	if client.maxRetries != 5 {
		t.Errorf("expected maxRetries 5, got %d", client.maxRetries)
	}
	if client.retryDelay != 2*time.Second {
		t.Errorf("expected retryDelay 2s, got %v", client.retryDelay)
	}
	if client.retryBackoff != 1.5 {
		t.Errorf("expected retryBackoff 1.5, got %f", client.retryBackoff)
	}
}

func TestDefaultConfig(t *testing.T) {
	t.Parallel()

	client := NewClient("key", "secret")

	if client.baseURL != DefaultBaseURL {
		t.Errorf("expected default baseURL, got %s", client.baseURL)
	}
	if client.maxRetries != DefaultMaxRetries {
		t.Errorf("expected default maxRetries, got %d", client.maxRetries)
	}
	if client.retryDelay != DefaultRetryDelay {
		t.Errorf("expected default retryDelay, got %v", client.retryDelay)
	}
	if client.retryBackoff != DefaultRetryBackoff {
		t.Errorf("expected default retryBackoff, got %f", client.retryBackoff)
	}
}

func TestMultipleOptions(t *testing.T) {
	t.Parallel()

	client := NewClient("key", "secret",
		WithTimeout(45*time.Second),
		WithRetry(10, 500*time.Millisecond, 3.0),
		WithBaseURL("https://test.api.com"),
	)

	if client.baseURL != "https://test.api.com" {
		t.Errorf("expected baseURL 'https://test.api.com', got %s", client.baseURL)
	}
	if client.maxRetries != 10 {
		t.Errorf("expected maxRetries 10, got %d", client.maxRetries)
	}
	if client.retryDelay != 500*time.Millisecond {
		t.Errorf("expected retryDelay 500ms, got %v", client.retryDelay)
	}
	if client.retryBackoff != 3.0 {
		t.Errorf("expected retryBackoff 3.0, got %f", client.retryBackoff)
	}
	if client.httpClient.Timeout != 45*time.Second {
		t.Errorf("expected timeout 45s, got %v", client.httpClient.Timeout)
	}
}
