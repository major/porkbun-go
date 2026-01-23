// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient(t *testing.T) {
	t.Parallel()

	client := NewClient("pk1_test", "sk1_test")

	if client.apiKey != "pk1_test" {
		t.Errorf("expected apiKey 'pk1_test', got %s", client.apiKey)
	}
	if client.secretKey != "sk1_test" {
		t.Errorf("expected secretKey 'sk1_test', got %s", client.secretKey)
	}
	if client.DNS == nil {
		t.Error("expected DNS service to be initialized")
	}
	if client.DNSSEC == nil {
		t.Error("expected DNSSEC service to be initialized")
	}
	if client.Domains == nil {
		t.Error("expected Domains service to be initialized")
	}
	if client.SSL == nil {
		t.Error("expected SSL service to be initialized")
	}
}

func TestNewClientFromEnv(t *testing.T) {
	t.Run("both variables set", func(t *testing.T) {
		t.Setenv("PORKBUN_API_KEY", "pk1_env_test")
		t.Setenv("PORKBUN_SECRET_KEY", "sk1_env_test")

		client, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if client.apiKey != "pk1_env_test" {
			t.Errorf("expected apiKey 'pk1_env_test', got %s", client.apiKey)
		}
		if client.secretKey != "sk1_env_test" {
			t.Errorf("expected secretKey 'sk1_env_test', got %s", client.secretKey)
		}
	})

	t.Run("missing API key", func(t *testing.T) {
		t.Setenv("PORKBUN_API_KEY", "")
		t.Setenv("PORKBUN_SECRET_KEY", "sk1_test")

		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error for missing API key")
		}
		if !containsAny(err.Error(), "PORKBUN_API_KEY") {
			t.Errorf("expected error to mention PORKBUN_API_KEY, got: %v", err)
		}
	})

	t.Run("missing secret key", func(t *testing.T) {
		t.Setenv("PORKBUN_API_KEY", "pk1_test")
		t.Setenv("PORKBUN_SECRET_KEY", "")

		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error for missing secret key")
		}
		if !containsAny(err.Error(), "PORKBUN_SECRET_KEY") {
			t.Errorf("expected error to mention PORKBUN_SECRET_KEY, got: %v", err)
		}
	})
}

func TestClient_Ping(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ping" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{
			"status": "SUCCESS",
			"yourIp": "1.2.3.4",
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	resp, err := client.Ping(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.YourIP != "1.2.3.4" {
		t.Errorf("expected YourIP '1.2.3.4', got %s", resp.YourIP)
	}
}

func TestClient_CheckResponse_HTTPErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		errType    error
	}{
		{"unauthorized", http.StatusUnauthorized, ErrAuthentication},
		{"forbidden", http.StatusForbidden, ErrAuthentication},
		{"not found", http.StatusNotFound, ErrNotFound},
		{"rate limit", http.StatusTooManyRequests, ErrRateLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				resp := map[string]any{"status": "ERROR", "message": "error"}
				_ = json.NewEncoder(w).Encode(resp)
			}))
			defer server.Close()

			client := NewClient("key", "secret", WithBaseURL(server.URL), WithRetry(0, 0, 0))
			_, err := client.Ping(context.Background())
			if err == nil {
				t.Fatal("expected error")
			}

			if !errors.Is(err, tt.errType) {
				t.Errorf("expected %v, got %v", tt.errType, err)
			}
		})
	}
}

func TestClient_CheckResponse_APIErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		message string
		errType error
	}{
		{"invalid api key", "Invalid API key", ErrAuthentication},
		{"not found", "domain not found", ErrNotFound},
		{"does not exist", "record does not exist", ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				resp := map[string]any{"status": "ERROR", "message": tt.message}
				_ = json.NewEncoder(w).Encode(resp)
			}))
			defer server.Close()

			client := NewClient("key", "secret", WithBaseURL(server.URL), WithRetry(0, 0, 0))
			_, err := client.Ping(context.Background())
			if err == nil {
				t.Fatal("expected error")
			}

			if !errors.Is(err, tt.errType) {
				t.Errorf("expected %v, got %v", tt.errType, err)
			}
		})
	}
}

func TestClient_InvalidJSONResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not valid json"))
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL), WithRetry(0, 0, 0))
	_, err := client.Ping(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}

	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Errorf("expected *Error, got %T", err)
	}
}

func TestClient_ContextCancellation(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{"status": "SUCCESS", "yourIp": "1.2.3.4"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.Ping(ctx)
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}

func TestContainsAny(t *testing.T) {
	t.Parallel()

	tests := []struct {
		s       string
		substrs []string
		want    bool
	}{
		{"hello world", []string{"world"}, true},
		{"hello world", []string{"WORLD"}, true},
		{"hello world", []string{"foo", "bar"}, false},
		{"Invalid API key", []string{"invalid api key"}, true},
		{"", []string{"test"}, false},
	}

	for _, tt := range tests {
		got := containsAny(tt.s, tt.substrs...)
		if got != tt.want {
			t.Errorf("containsAny(%q, %v) = %v, want %v", tt.s, tt.substrs, got, tt.want)
		}
	}
}
