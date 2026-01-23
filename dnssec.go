// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"context"
	"fmt"
)

// DNSSECRecord represents a DNSSEC record at the registry.
type DNSSECRecord struct {
	KeyTag     string `json:"keyTag"`
	Algorithm  string `json:"alg"`
	DigestType string `json:"digestType"`
	Digest     string `json:"digest"`
}

// DNSSECRecordCreate represents a request to create a DNSSEC record.
// Note: maxSigLife and keyData fields are optional and registry-specific.
type DNSSECRecordCreate struct {
	KeyTag          string `json:"keyTag"`
	Algorithm       string `json:"alg"`
	DigestType      string `json:"digestType"`
	Digest          string `json:"digest"`
	MaxSigLife      string `json:"maxSigLife,omitempty"`
	KeyDataFlags    string `json:"keyDataFlags,omitempty"`
	KeyDataProtocol string `json:"keyDataProtocol,omitempty"`
	KeyDataAlgo     string `json:"keyDataAlgo,omitempty"`
	KeyDataPubKey   string `json:"keyDataPubKey,omitempty"`
}

// Get retrieves DNSSEC records for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNSSEC%20Get%20Records
func (s *DNSSECService) Get(ctx context.Context, domain string) ([]*DNSSECRecord, error) {
	var resp struct {
		apiResponse
		Records map[string]*DNSSECRecord `json:"records"`
	}

	if err := s.client.do(ctx, fmt.Sprintf("/dns/getDnssecRecords/%s", domain), nil, &resp); err != nil {
		return nil, err
	}

	var records []*DNSSECRecord
	for _, r := range resp.Records {
		records = append(records, r)
	}

	return records, nil
}

// Create creates a DNSSEC record at the registry.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNSSEC%20Create%20Record
func (s *DNSSECService) Create(ctx context.Context, domain string, record *DNSSECRecordCreate) error {
	body := map[string]any{
		"keyTag":     record.KeyTag,
		"alg":        record.Algorithm,
		"digestType": record.DigestType,
		"digest":     record.Digest,
	}

	if record.MaxSigLife != "" {
		body["maxSigLife"] = record.MaxSigLife
	}
	if record.KeyDataFlags != "" {
		body["keyDataFlags"] = record.KeyDataFlags
	}
	if record.KeyDataProtocol != "" {
		body["keyDataProtocol"] = record.KeyDataProtocol
	}
	if record.KeyDataAlgo != "" {
		body["keyDataAlgo"] = record.KeyDataAlgo
	}
	if record.KeyDataPubKey != "" {
		body["keyDataPubKey"] = record.KeyDataPubKey
	}

	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/dns/createDnssecRecord/%s", domain), body, &resp)
}

// Delete removes a DNSSEC record from the registry.
// Note: Most registries will delete all records with matching data, not just the one with the matching key tag.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#DNSSEC%20Delete%20Record
func (s *DNSSECService) Delete(ctx context.Context, domain, keyTag string) error {
	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/dns/deleteDnssecRecord/%s/%s", domain, keyTag), nil, &resp)
}
