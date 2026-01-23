// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewClient("test-api-key", "test-secret-key", WithBaseURL(server.URL))
}

func TestDNSService_List(t *testing.T) {
	t.Parallel()

	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/dns/retrieve/example.com" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{
			"status": "SUCCESS",
			"records": []map[string]string{
				{"id": "123", "name": "example.com", "type": "A", "content": "1.2.3.4", "ttl": "600", "prio": "0"},
				{"id": "456", "name": "www.example.com", "type": "A", "content": "1.2.3.5", "ttl": "600", "prio": "0"},
			},
		}
		json.NewEncoder(w).Encode(resp)
	})

	records, err := client.DNS.List(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}

	if records[0].ID != "123" {
		t.Errorf("expected ID 123, got %s", records[0].ID)
	}
	if records[0].Content != "1.2.3.4" {
		t.Errorf("expected content 1.2.3.4, got %s", records[0].Content)
	}
}

func TestDNSService_Create(t *testing.T) {
	t.Parallel()

	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)

		if body["type"] != "A" {
			t.Errorf("expected type A, got %v", body["type"])
		}
		if body["content"] != "1.2.3.4" {
			t.Errorf("expected content 1.2.3.4, got %v", body["content"])
		}
		if body["name"] != "www" {
			t.Errorf("expected name www, got %v", body["name"])
		}

		resp := map[string]any{
			"status": "SUCCESS",
			"id":     12345,
		}
		json.NewEncoder(w).Encode(resp)
	})

	record, err := NewARecord("1.2.3.4", WithName("www"))
	if err != nil {
		t.Fatalf("failed to create record: %v", err)
	}

	id, err := client.DNS.Create(context.Background(), "example.com", record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if id != "12345" {
		t.Errorf("expected ID 12345, got %s", id)
	}
}

func TestDNSService_Delete(t *testing.T) {
	t.Parallel()

	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/delete/example.com/123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{"status": "SUCCESS"}
		json.NewEncoder(w).Encode(resp)
	})

	err := client.DNS.Delete(context.Background(), "example.com", "123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewARecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewARecord("192.168.1.1", WithName("www"), WithTTL(3600))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeA {
		t.Errorf("expected type A, got %s", record.Type)
	}
	if record.Content != "192.168.1.1" {
		t.Errorf("expected content 192.168.1.1, got %s", record.Content)
	}
	if record.Name != "www" {
		t.Errorf("expected name www, got %s", record.Name)
	}
	if record.TTL != 3600 {
		t.Errorf("expected TTL 3600, got %d", record.TTL)
	}
}

func TestNewARecord_InvalidIP(t *testing.T) {
	t.Parallel()

	_, err := NewARecord("not-an-ip")
	if err == nil {
		t.Fatal("expected error for invalid IP")
	}

	var validationErr *ValidationError
	if !isErrorType(err, &validationErr) {
		t.Errorf("expected ValidationError, got %T", err)
	}
}

func TestNewARecord_InvalidTTL(t *testing.T) {
	t.Parallel()

	_, err := NewARecord("192.168.1.1", WithTTL(100))
	if err == nil {
		t.Fatal("expected error for TTL below minimum")
	}

	var validationErr *ValidationError
	if !isErrorType(err, &validationErr) {
		t.Errorf("expected ValidationError, got %T", err)
	}
}

func TestNewAAAARecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewAAAARecord("2001:db8::1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeAAAA {
		t.Errorf("expected type AAAA, got %s", record.Type)
	}
}

func TestNewAAAARecord_InvalidIPv4(t *testing.T) {
	t.Parallel()

	_, err := NewAAAARecord("192.168.1.1")
	if err == nil {
		t.Fatal("expected error for IPv4 address in AAAA record")
	}
}

func TestNewMXRecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewMXRecord("mail.example.com", 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeMX {
		t.Errorf("expected type MX, got %s", record.Type)
	}
	if *record.Priority != 10 {
		t.Errorf("expected priority 10, got %d", *record.Priority)
	}
}

func TestNewMXRecord_NegativePriority(t *testing.T) {
	t.Parallel()

	_, err := NewMXRecord("mail.example.com", -1)
	if err == nil {
		t.Fatal("expected error for negative priority")
	}
}
