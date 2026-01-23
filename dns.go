// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"context"
	"fmt"
)

// List retrieves all DNS records for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNS%20Retrieve%20Records%20by%20Domain%20or%20ID
func (s *DNSService) List(ctx context.Context, domain string) ([]*DNSRecordResponse, error) {
	var resp struct {
		apiResponse
		Records []*DNSRecordResponse `json:"records"`
	}

	if err := s.client.do(ctx, fmt.Sprintf("/dns/retrieve/%s", domain), nil, &resp); err != nil {
		return nil, err
	}

	return resp.Records, nil
}

// Get retrieves a specific DNS record by ID.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNS%20Retrieve%20Records%20by%20Domain%20or%20ID
func (s *DNSService) Get(ctx context.Context, domain, recordID string) (*DNSRecordResponse, error) {
	var resp struct {
		apiResponse
		Records []*DNSRecordResponse `json:"records"`
	}

	if err := s.client.do(ctx, fmt.Sprintf("/dns/retrieve/%s/%s", domain, recordID), nil, &resp); err != nil {
		return nil, err
	}

	if len(resp.Records) == 0 {
		return nil, nil
	}

	return resp.Records[0], nil
}

// GetByNameType retrieves DNS records by subdomain and type.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNS%20Retrieve%20Records%20by%20Domain,%20Subdomain%20and%20Type
func (s *DNSService) GetByNameType(ctx context.Context, domain string, recordType RecordType, subdomain string) ([]*DNSRecordResponse, error) {
	endpoint := fmt.Sprintf("/dns/retrieveByNameType/%s/%s", domain, recordType)
	if subdomain != "" {
		endpoint = fmt.Sprintf("%s/%s", endpoint, subdomain)
	}

	var resp struct {
		apiResponse
		Records []*DNSRecordResponse `json:"records"`
	}

	if err := s.client.do(ctx, endpoint, nil, &resp); err != nil {
		return nil, err
	}

	return resp.Records, nil
}

// Create creates a new DNS record.
// Returns the ID of the created record.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNS%20Create%20Record
func (s *DNSService) Create(ctx context.Context, domain string, record *DNSRecord) (string, error) {
	body := map[string]any{
		"type":    record.Type,
		"content": record.Content,
	}

	if record.Name != "" {
		body["name"] = record.Name
	}
	if record.TTL > 0 {
		body["ttl"] = fmt.Sprintf("%d", record.TTL)
	}
	if record.Priority != nil {
		body["prio"] = fmt.Sprintf("%d", *record.Priority)
	}
	if record.Notes != "" {
		body["notes"] = record.Notes
	}

	var resp struct {
		apiResponse
		ID any `json:"id"`
	}

	if err := s.client.do(ctx, fmt.Sprintf("/dns/create/%s", domain), body, &resp); err != nil {
		return "", err
	}

	// API returns ID as number or string depending on context
	switch v := resp.ID.(type) {
	case float64:
		return fmt.Sprintf("%.0f", v), nil
	case string:
		return v, nil
	default:
		return fmt.Sprintf("%v", v), nil
	}
}

// Edit updates an existing DNS record by ID.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNS%20Edit%20Record%20by%20Domain%20and%20ID
func (s *DNSService) Edit(ctx context.Context, domain, recordID string, record *DNSRecord) error {
	body := map[string]any{
		"type":    record.Type,
		"content": record.Content,
	}

	if record.Name != "" {
		body["name"] = record.Name
	}
	if record.TTL > 0 {
		body["ttl"] = fmt.Sprintf("%d", record.TTL)
	}
	if record.Priority != nil {
		body["prio"] = fmt.Sprintf("%d", *record.Priority)
	}
	if record.Notes != "" {
		body["notes"] = record.Notes
	}

	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/dns/edit/%s/%s", domain, recordID), body, &resp)
}

// EditByNameType updates all records matching subdomain and type.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNS%20Edit%20Record%20by%20Domain,%20Subdomain%20and%20Type
func (s *DNSService) EditByNameType(ctx context.Context, domain string, recordType RecordType, subdomain string, opts ...EditOption) error {
	endpoint := fmt.Sprintf("/dns/editByNameType/%s/%s", domain, recordType)
	if subdomain != "" {
		endpoint = fmt.Sprintf("%s/%s", endpoint, subdomain)
	}

	cfg := &editConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	body := make(map[string]any)
	if cfg.content != nil {
		body["content"] = *cfg.content
	}
	if cfg.ttl != nil {
		body["ttl"] = fmt.Sprintf("%d", *cfg.ttl)
	}
	if cfg.priority != nil {
		body["prio"] = fmt.Sprintf("%d", *cfg.priority)
	}
	if cfg.notes != nil {
		body["notes"] = *cfg.notes
	}

	var resp apiResponse
	return s.client.do(ctx, endpoint, body, &resp)
}

// Delete removes a DNS record by ID.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNS%20Delete%20Record%20by%20Domain%20and%20ID
func (s *DNSService) Delete(ctx context.Context, domain, recordID string) error {
	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/dns/delete/%s/%s", domain, recordID), nil, &resp)
}

// DeleteByNameType deletes all records matching subdomain and type.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNS%20Delete%20Records%20by%20Domain,%20Subdomain%20and%20Type
func (s *DNSService) DeleteByNameType(ctx context.Context, domain string, recordType RecordType, subdomain string) error {
	endpoint := fmt.Sprintf("/dns/deleteByNameType/%s/%s", domain, recordType)
	if subdomain != "" {
		endpoint = fmt.Sprintf("%s/%s", endpoint, subdomain)
	}

	var resp apiResponse
	return s.client.do(ctx, endpoint, nil, &resp)
}

// EditOption configures an EditByNameType operation.
type EditOption func(*editConfig)

type editConfig struct {
	content  *string
	ttl      *int
	priority *int
	notes    *string
}

// WithContent sets the new content value.
func WithContent(content string) EditOption {
	return func(c *editConfig) {
		c.content = &content
	}
}

// WithEditTTL sets the new TTL value.
func WithEditTTL(ttl int) EditOption {
	return func(c *editConfig) {
		c.ttl = &ttl
	}
}

// WithPriority sets the new priority value.
func WithPriority(priority int) EditOption {
	return func(c *editConfig) {
		c.priority = &priority
	}
}

// WithEditNotes sets the new notes value.
// Pass empty string to clear notes.
func WithEditNotes(notes string) EditOption {
	return func(c *editConfig) {
		c.notes = &notes
	}
}
