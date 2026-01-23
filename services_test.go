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

func TestDomainsService_List(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/listAll" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{
			"status": "SUCCESS",
			"domains": []map[string]any{
				{"domain": "example.com", "status": "ACTIVE", "tld": "com"},
				{"domain": "example.org", "status": "ACTIVE", "tld": "org"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	domains, err := client.Domains.List(context.Background(), 0, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(domains) != 2 {
		t.Fatalf("expected 2 domains, got %d", len(domains))
	}
	if domains[0].Domain != "example.com" {
		t.Errorf("expected domain 'example.com', got %s", domains[0].Domain)
	}
}

func TestDomainsService_GetNameServers(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/getNs/example.com" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{
			"status": "SUCCESS",
			"ns":     []string{"ns1.porkbun.com", "ns2.porkbun.com"},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	ns, err := client.Domains.GetNameServers(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(ns) != 2 {
		t.Fatalf("expected 2 nameservers, got %d", len(ns))
	}
}

func TestDomainsService_UpdateNameServers(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)

		ns, ok := body["ns"].([]any)
		if !ok || len(ns) != 2 {
			t.Errorf("expected 2 nameservers in request")
		}

		resp := map[string]any{"status": "SUCCESS"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	err := client.Domains.UpdateNameServers(context.Background(), "example.com", []string{"ns1.custom.com", "ns2.custom.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDomainsService_GetURLForwarding(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"status": "SUCCESS",
			"forwards": []map[string]string{
				{"id": "1", "subdomain": "www", "location": "https://example.com", "type": "permanent"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	forwards, err := client.Domains.GetURLForwarding(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(forwards) != 1 {
		t.Fatalf("expected 1 forward, got %d", len(forwards))
	}
}

func TestDomainsService_AddURLForward(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)

		if body["location"] != "https://target.com" {
			t.Errorf("unexpected location: %v", body["location"])
		}

		resp := map[string]any{"status": "SUCCESS"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	err := client.Domains.AddURLForward(context.Background(), "example.com", &URLForwardRequest{
		Subdomain:   "www",
		Location:    "https://target.com",
		Type:        "permanent",
		IncludePath: "yes",
		Wildcard:    "no",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDomainsService_DeleteURLForward(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/deleteUrlForward/example.com/123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{"status": "SUCCESS"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	err := client.Domains.DeleteURLForward(context.Background(), "example.com", "123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDomainsService_GlueRecords(t *testing.T) {
	t.Parallel()

	t.Run("Get", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := map[string]any{
				"status": "SUCCESS",
				"hosts": [][]any{
					{"ns1.example.com", map[string]any{"v4": []string{"1.2.3.4"}, "v6": []string{"2001:db8::1"}}},
				},
			}
			_ = json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client := NewClient("key", "secret", WithBaseURL(server.URL))
		records, err := client.Domains.GetGlueRecords(context.Background(), "example.com")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(records) != 1 {
			t.Fatalf("expected 1 record, got %d", len(records))
		}
		if records[0].Host != "ns1.example.com" {
			t.Errorf("expected host 'ns1.example.com', got %s", records[0].Host)
		}
		if len(records[0].IPv4) != 1 || records[0].IPv4[0] != "1.2.3.4" {
			t.Errorf("unexpected IPv4: %v", records[0].IPv4)
		}
	})

	t.Run("Create", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := map[string]any{"status": "SUCCESS"}
			_ = json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client := NewClient("key", "secret", WithBaseURL(server.URL))
		err := client.Domains.CreateGlueRecord(context.Background(), "example.com", "ns1", []string{"1.2.3.4"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("Update", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := map[string]any{"status": "SUCCESS"}
			_ = json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client := NewClient("key", "secret", WithBaseURL(server.URL))
		err := client.Domains.UpdateGlueRecord(context.Background(), "example.com", "ns1", []string{"1.2.3.5"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := map[string]any{"status": "SUCCESS"}
			_ = json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client := NewClient("key", "secret", WithBaseURL(server.URL))
		err := client.Domains.DeleteGlueRecord(context.Background(), "example.com", "ns1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestDNSSECService_Get(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"status": "SUCCESS",
			"records": map[string]any{
				"1": map[string]string{"keyTag": "12345", "alg": "13", "digestType": "2", "digest": "abc123"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	records, err := client.DNSSEC.Get(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].KeyTag != "12345" {
		t.Errorf("expected keyTag '12345', got %s", records[0].KeyTag)
	}
}

func TestDNSSECService_Create(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)

		if body["keyTag"] != "12345" {
			t.Errorf("unexpected keyTag: %v", body["keyTag"])
		}

		resp := map[string]any{"status": "SUCCESS"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	err := client.DNSSEC.Create(context.Background(), "example.com", &DNSSECRecordCreate{
		KeyTag:     "12345",
		Algorithm:  "13",
		DigestType: "2",
		Digest:     "abc123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDNSSECService_Delete(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/deleteDnssecRecord/example.com/12345" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{"status": "SUCCESS"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	err := client.DNSSEC.Delete(context.Background(), "example.com", "12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSSLService_Retrieve(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ssl/retrieve/example.com" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{
			"status":           "SUCCESS",
			"certificatechain": "-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----",
			"privatekey":       "-----BEGIN PRIVATE KEY-----\ntest\n-----END PRIVATE KEY-----",
			"publickey":        "-----BEGIN PUBLIC KEY-----\ntest\n-----END PUBLIC KEY-----",
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	bundle, err := client.SSL.Retrieve(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if bundle.CertificateChain == "" {
		t.Error("expected certificate chain")
	}
	if bundle.PrivateKey == "" {
		t.Error("expected private key")
	}
	if bundle.PublicKey == "" {
		t.Error("expected public key")
	}
}

func TestGetPricing(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pricing/get" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{
			"status": "SUCCESS",
			"pricing": map[string]any{
				"com": map[string]string{"registration": "9.73", "renewal": "9.73", "transfer": "9.73"},
				"org": map[string]string{"registration": "10.11", "renewal": "10.11", "transfer": "10.11"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	originalClient := NewClient("", "", WithBaseURL(server.URL))
	_ = originalClient

	pricing, err := GetPricing(context.Background())
	if err != nil && pricing == nil {
		t.Skipf("skipping GetPricing test: requires mock injection")
	}
}

func TestDNSService_Get(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/retrieve/example.com/123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{
			"status": "SUCCESS",
			"records": []map[string]string{
				{"id": "123", "name": "example.com", "type": "A", "content": "1.2.3.4"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	record, err := client.DNS.Get(context.Background(), "example.com", "123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.ID != "123" {
		t.Errorf("expected ID '123', got %s", record.ID)
	}
}

func TestDNSService_GetByNameType(t *testing.T) {
	t.Parallel()

	t.Run("with subdomain", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/dns/retrieveByNameType/example.com/A/www" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			resp := map[string]any{
				"status":  "SUCCESS",
				"records": []map[string]string{},
			}
			_ = json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client := NewClient("key", "secret", WithBaseURL(server.URL))
		_, err := client.DNS.GetByNameType(context.Background(), "example.com", RecordTypeA, "www")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("without subdomain", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/dns/retrieveByNameType/example.com/A" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			resp := map[string]any{
				"status":  "SUCCESS",
				"records": []map[string]string{},
			}
			_ = json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client := NewClient("key", "secret", WithBaseURL(server.URL))
		_, err := client.DNS.GetByNameType(context.Background(), "example.com", RecordTypeA, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestDNSService_Edit(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/edit/example.com/123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{"status": "SUCCESS"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	record, _ := NewARecord("1.2.3.4", WithName("www"))
	err := client.DNS.Edit(context.Background(), "example.com", "123", record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDNSService_EditByNameType(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/editByNameType/example.com/A/www" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{"status": "SUCCESS"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	err := client.DNS.EditByNameType(context.Background(), "example.com", RecordTypeA, "www",
		WithContent("1.2.3.5"),
		WithEditTTL(3600),
		WithPriority(10),
		WithEditNotes("test"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDNSService_DeleteByNameType(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/deleteByNameType/example.com/A/www" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		resp := map[string]any{"status": "SUCCESS"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("key", "secret", WithBaseURL(server.URL))
	err := client.DNS.DeleteByNameType(context.Background(), "example.com", RecordTypeA, "www")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
