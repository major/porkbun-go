// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"errors"
	"testing"
)

func TestNewTXTRecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewTXTRecord("v=spf1 include:_spf.google.com ~all")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeTXT {
		t.Errorf("expected type TXT, got %s", record.Type)
	}
	if record.Content != "v=spf1 include:_spf.google.com ~all" {
		t.Errorf("unexpected content: %s", record.Content)
	}
}

func TestNewTXTRecord_EmptyContent(t *testing.T) {
	t.Parallel()

	// TXT records allow empty content (valid use case)
	record, err := NewTXTRecord("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if record.Type != RecordTypeTXT {
		t.Errorf("expected type TXT, got %s", record.Type)
	}
}

func TestNewTXTRecord_InvalidTTL(t *testing.T) {
	t.Parallel()

	_, err := NewTXTRecord("test", WithTTL(100))
	if err == nil {
		t.Fatal("expected error for TTL below minimum")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewCNAMERecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewCNAMERecord("example.github.io", WithName("www"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeCNAME {
		t.Errorf("expected type CNAME, got %s", record.Type)
	}
	if record.Content != "example.github.io" {
		t.Errorf("unexpected content: %s", record.Content)
	}
	if record.Name != "www" {
		t.Errorf("expected name www, got %s", record.Name)
	}
}

func TestNewCNAMERecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewCNAMERecord("")
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewALIASRecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewALIASRecord("example.github.io")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeALIAS {
		t.Errorf("expected type ALIAS, got %s", record.Type)
	}
}

func TestNewALIASRecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewALIASRecord("")
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewNSRecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewNSRecord("ns1.example.com", WithName("sub"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeNS {
		t.Errorf("expected type NS, got %s", record.Type)
	}
	if record.Name != "sub" {
		t.Errorf("expected name sub, got %s", record.Name)
	}
}

func TestNewNSRecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewNSRecord("")
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewSRVRecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewSRVRecord("5 5060 sipserver.example.com", 10, WithName("_sip._tcp"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeSRV {
		t.Errorf("expected type SRV, got %s", record.Type)
	}
	if *record.Priority != 10 {
		t.Errorf("expected priority 10, got %d", *record.Priority)
	}
	if record.Name != "_sip._tcp" {
		t.Errorf("expected name _sip._tcp, got %s", record.Name)
	}
}

func TestNewSRVRecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewSRVRecord("", 10)
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewSRVRecord_NegativePriority(t *testing.T) {
	t.Parallel()

	_, err := NewSRVRecord("5 5060 sip.example.com", -1)
	if err == nil {
		t.Fatal("expected error for negative priority")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewTLSARecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewTLSARecord("3 1 1 abc123def456", WithName("_443._tcp"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeTLSA {
		t.Errorf("expected type TLSA, got %s", record.Type)
	}
	if record.Name != "_443._tcp" {
		t.Errorf("expected name _443._tcp, got %s", record.Name)
	}
}

func TestNewTLSARecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewTLSARecord("")
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewCAARecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewCAARecord(`0 issue "letsencrypt.org"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeCAA {
		t.Errorf("expected type CAA, got %s", record.Type)
	}
}

func TestNewCAARecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewCAARecord("")
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewHTTPSRecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewHTTPSRecord(`. alpn="h2,h3"`, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeHTTPS {
		t.Errorf("expected type HTTPS, got %s", record.Type)
	}
	if *record.Priority != 1 {
		t.Errorf("expected priority 1, got %d", *record.Priority)
	}
}

func TestNewHTTPSRecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewHTTPSRecord("", 1)
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewHTTPSRecord_NegativePriority(t *testing.T) {
	t.Parallel()

	_, err := NewHTTPSRecord(".", -1)
	if err == nil {
		t.Fatal("expected error for negative priority")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewSVCBRecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewSVCBRecord("target.example.com", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeSVCB {
		t.Errorf("expected type SVCB, got %s", record.Type)
	}
	if *record.Priority != 1 {
		t.Errorf("expected priority 1, got %d", *record.Priority)
	}
}

func TestNewSVCBRecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewSVCBRecord("", 1)
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewSVCBRecord_NegativePriority(t *testing.T) {
	t.Parallel()

	_, err := NewSVCBRecord("target.example.com", -1)
	if err == nil {
		t.Fatal("expected error for negative priority")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewSSHFPRecord_Valid(t *testing.T) {
	t.Parallel()

	record, err := NewSSHFPRecord("1 1 abc123def456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Type != RecordTypeSSHFP {
		t.Errorf("expected type SSHFP, got %s", record.Type)
	}
}

func TestNewSSHFPRecord_EmptyContent(t *testing.T) {
	t.Parallel()

	_, err := NewSSHFPRecord("")
	if err == nil {
		t.Fatal("expected error for empty content")
	}

	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestRecordOptions(t *testing.T) {
	t.Parallel()

	record, err := NewARecord("192.168.1.1",
		WithName("www"),
		WithTTL(3600),
		WithNotes("Test notes"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Name != "www" {
		t.Errorf("expected name www, got %s", record.Name)
	}
	if record.TTL != 3600 {
		t.Errorf("expected TTL 3600, got %d", record.TTL)
	}
	if record.Notes != "Test notes" {
		t.Errorf("expected notes 'Test notes', got %s", record.Notes)
	}
}

func TestDNSRecordResponse_TTLInt(t *testing.T) {
	t.Parallel()

	r := &DNSRecordResponse{TTL: "3600"}
	if r.TTLInt() != 3600 {
		t.Errorf("expected 3600, got %d", r.TTLInt())
	}

	r2 := &DNSRecordResponse{TTL: "invalid"}
	if r2.TTLInt() != 0 {
		t.Errorf("expected 0 for invalid TTL, got %d", r2.TTLInt())
	}
}

func TestDNSRecordResponse_PriorityInt(t *testing.T) {
	t.Parallel()

	r := &DNSRecordResponse{Priority: "10"}
	if r.PriorityInt() != 10 {
		t.Errorf("expected 10, got %d", r.PriorityInt())
	}

	r2 := &DNSRecordResponse{Priority: "invalid"}
	if r2.PriorityInt() != 0 {
		t.Errorf("expected 0 for invalid priority, got %d", r2.PriorityInt())
	}
}
