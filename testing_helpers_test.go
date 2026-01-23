// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// testClient creates a test client with a mock server.
// The server is automatically cleaned up when the test finishes.
func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewClient("test-api-key", "test-secret-key", WithBaseURL(server.URL))
}

// testClientNoRetry creates a test client with retries disabled.
// Useful for testing error conditions without retry delays.
func testClientNoRetry(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewClient("test-api-key", "test-secret-key", WithBaseURL(server.URL), WithRetry(0, 0, 0))
}

// writeJSON encodes v as JSON to the response writer.
func writeJSON(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Fatalf("failed to encode JSON: %v", err)
	}
}

// successResponse returns a base API success response, optionally merged with extra fields.
func successResponse(extra ...map[string]any) map[string]any {
	resp := map[string]any{"status": "SUCCESS"}
	for _, m := range extra {
		for k, v := range m {
			resp[k] = v
		}
	}
	return resp
}

// errorResponse returns a base API error response.
func errorResponse(message string) map[string]any {
	return map[string]any{"status": "ERROR", "message": message}
}
