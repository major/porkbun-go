// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"fmt"
	"net"
	"strconv"
)

// RecordType represents a DNS record type supported by Porkbun.
type RecordType string

const (
	RecordTypeA     RecordType = "A"
	RecordTypeAAAA  RecordType = "AAAA"
	RecordTypeMX    RecordType = "MX"
	RecordTypeTXT   RecordType = "TXT"
	RecordTypeCNAME RecordType = "CNAME"
	RecordTypeALIAS RecordType = "ALIAS"
	RecordTypeNS    RecordType = "NS"
	RecordTypeSRV   RecordType = "SRV"
	RecordTypeTLSA  RecordType = "TLSA"
	RecordTypeCAA   RecordType = "CAA"
	RecordTypeHTTPS RecordType = "HTTPS"
	RecordTypeSVCB  RecordType = "SVCB"
	RecordTypeSSHFP RecordType = "SSHFP"
)

const minTTL = 600

// DNSRecord represents a DNS record to create or update.
// Use the New*Record constructor functions for validation.
type DNSRecord struct {
	Type     RecordType `json:"type"`
	Name     string     `json:"name,omitempty"`
	Content  string     `json:"content"`
	TTL      int        `json:"ttl,omitempty"`
	Priority *int       `json:"prio,omitempty"`
	Notes    string     `json:"notes,omitempty"`
}

// DNSRecordResponse represents a DNS record returned by the API.
type DNSRecordResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Content  string `json:"content"`
	TTL      string `json:"ttl"`
	Priority string `json:"prio"`
	Notes    string `json:"notes"`
}

// TTLInt returns the TTL as an integer.
func (r *DNSRecordResponse) TTLInt() int {
	v, _ := strconv.Atoi(r.TTL)
	return v
}

// PriorityInt returns the priority as an integer.
func (r *DNSRecordResponse) PriorityInt() int {
	v, _ := strconv.Atoi(r.Priority)
	return v
}

// NewARecord creates a validated A record (IPv4).
func NewARecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	if net.ParseIP(content) == nil || net.ParseIP(content).To4() == nil {
		return nil, &ValidationError{
			Err:   &Error{Message: fmt.Sprintf("invalid IPv4 address: %s", content)},
			Field: "content",
		}
	}
	return newRecord(RecordTypeA, content, nil, opts)
}

// NewAAAARecord creates a validated AAAA record (IPv6).
func NewAAAARecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	ip := net.ParseIP(content)
	if ip == nil || ip.To4() != nil {
		return nil, &ValidationError{
			Err:   &Error{Message: fmt.Sprintf("invalid IPv6 address: %s", content)},
			Field: "content",
		}
	}
	return newRecord(RecordTypeAAAA, content, nil, opts)
}

// NewMXRecord creates a validated MX record.
func NewMXRecord(content string, priority int, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "MX record content (mail server) cannot be empty"},
			Field: "content",
		}
	}
	if priority < 0 {
		return nil, &ValidationError{
			Err:   &Error{Message: fmt.Sprintf("priority must be non-negative, got %d", priority)},
			Field: "priority",
		}
	}
	return newRecord(RecordTypeMX, content, &priority, opts)
}

// NewTXTRecord creates a validated TXT record.
func NewTXTRecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	return newRecord(RecordTypeTXT, content, nil, opts)
}

// NewCNAMERecord creates a validated CNAME record.
func NewCNAMERecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "CNAME record content (target) cannot be empty"},
			Field: "content",
		}
	}
	return newRecord(RecordTypeCNAME, content, nil, opts)
}

// NewALIASRecord creates a validated ALIAS record.
func NewALIASRecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "ALIAS record content (target) cannot be empty"},
			Field: "content",
		}
	}
	return newRecord(RecordTypeALIAS, content, nil, opts)
}

// NewNSRecord creates a validated NS record.
func NewNSRecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "NS record content (nameserver) cannot be empty"},
			Field: "content",
		}
	}
	return newRecord(RecordTypeNS, content, nil, opts)
}

// NewSRVRecord creates a validated SRV record.
// Content format: "weight port target" (e.g., "5 5060 sipserver.example.com")
func NewSRVRecord(content string, priority int, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "SRV record content cannot be empty"},
			Field: "content",
		}
	}
	if priority < 0 {
		return nil, &ValidationError{
			Err:   &Error{Message: fmt.Sprintf("priority must be non-negative, got %d", priority)},
			Field: "priority",
		}
	}
	return newRecord(RecordTypeSRV, content, &priority, opts)
}

// NewTLSARecord creates a validated TLSA record for DANE.
func NewTLSARecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "TLSA record content cannot be empty"},
			Field: "content",
		}
	}
	return newRecord(RecordTypeTLSA, content, nil, opts)
}

// NewCAARecord creates a validated CAA record.
// Content format: 'flags tag "value"' (e.g., '0 issue "letsencrypt.org"')
func NewCAARecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "CAA record content cannot be empty"},
			Field: "content",
		}
	}
	return newRecord(RecordTypeCAA, content, nil, opts)
}

// NewHTTPSRecord creates a validated HTTPS record.
func NewHTTPSRecord(content string, priority int, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "HTTPS record content cannot be empty"},
			Field: "content",
		}
	}
	if priority < 0 {
		return nil, &ValidationError{
			Err:   &Error{Message: fmt.Sprintf("priority must be non-negative, got %d", priority)},
			Field: "priority",
		}
	}
	return newRecord(RecordTypeHTTPS, content, &priority, opts)
}

// NewSVCBRecord creates a validated SVCB record.
func NewSVCBRecord(content string, priority int, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "SVCB record content cannot be empty"},
			Field: "content",
		}
	}
	if priority < 0 {
		return nil, &ValidationError{
			Err:   &Error{Message: fmt.Sprintf("priority must be non-negative, got %d", priority)},
			Field: "priority",
		}
	}
	return newRecord(RecordTypeSVCB, content, &priority, opts)
}

// NewSSHFPRecord creates a validated SSHFP record.
// Content format: "algorithm fingerprint_type fingerprint"
func NewSSHFPRecord(content string, opts ...RecordOption) (*DNSRecord, error) {
	if content == "" {
		return nil, &ValidationError{
			Err:   &Error{Message: "SSHFP record content cannot be empty"},
			Field: "content",
		}
	}
	return newRecord(RecordTypeSSHFP, content, nil, opts)
}

// RecordOption configures a DNS record.
type RecordOption func(*DNSRecord)

// WithName sets the subdomain name for the record.
// Use "" for root domain, "*" for wildcard.
func WithName(name string) RecordOption {
	return func(r *DNSRecord) {
		r.Name = name
	}
}

// WithTTL sets the TTL for the record. Minimum is 600 seconds.
func WithTTL(ttl int) RecordOption {
	return func(r *DNSRecord) {
		r.TTL = ttl
	}
}

// WithNotes sets notes for the record.
func WithNotes(notes string) RecordOption {
	return func(r *DNSRecord) {
		r.Notes = notes
	}
}

func validateTTL(ttl int) error {
	if ttl < minTTL {
		return &ValidationError{
			Err:   &Error{Message: fmt.Sprintf("TTL must be at least %d seconds, got %d", minTTL, ttl)},
			Field: "ttl",
		}
	}
	return nil
}

// newRecord creates a DNSRecord with common initialization, applies options, and validates TTL.
// This is the shared implementation for all New*Record constructors.
func newRecord(recordType RecordType, content string, priority *int, opts []RecordOption) (*DNSRecord, error) {
	r := &DNSRecord{
		Type:     recordType,
		Content:  content,
		TTL:      minTTL,
		Priority: priority,
	}
	for _, opt := range opts {
		opt(r)
	}
	if err := validateTTL(r.TTL); err != nil {
		return nil, err
	}
	return r, nil
}
