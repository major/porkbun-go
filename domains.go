// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"context"
	"fmt"
)

// DomainInfo represents a domain in your Porkbun account.
type DomainInfo struct {
	Domain       string        `json:"domain"`
	Status       string        `json:"status"`
	TLD          string        `json:"tld"`
	CreateDate   string        `json:"createDate"`
	ExpireDate   string        `json:"expireDate"`
	SecurityLock string        `json:"securityLock"`
	WhoisPrivacy string        `json:"whoisPrivacy"`
	AutoRenew    int           `json:"autoRenew"`
	NotLocal     int           `json:"notLocal"`
	Labels       []DomainLabel `json:"labels,omitempty"`
}

// DomainLabel represents a label attached to a domain.
type DomainLabel struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Color string `json:"color"`
}

// URLForward represents a URL forwarding rule.
type URLForward struct {
	ID          string `json:"id"`
	Subdomain   string `json:"subdomain"`
	Location    string `json:"location"`
	Type        string `json:"type"`
	IncludePath string `json:"includePath"`
	Wildcard    string `json:"wildcard"`
}

// URLForwardRequest represents a request to create a URL forward.
type URLForwardRequest struct {
	Subdomain   string `json:"subdomain,omitempty"`
	Location    string `json:"location"`
	Type        string `json:"type"`
	IncludePath string `json:"includePath"`
	Wildcard    string `json:"wildcard"`
}

// GlueRecord represents a glue record for a domain.
type GlueRecord struct {
	Host string   `json:"host"`
	IPv4 []string `json:"v4"`
	IPv6 []string `json:"v6"`
}

// List retrieves all domains in the account.
// Domains are returned in chunks of 1000. Use start parameter for pagination.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20List%20All
func (s *DomainsService) List(ctx context.Context, start int, includeLabels bool) ([]*DomainInfo, error) {
	body := map[string]any{}
	if start > 0 {
		body["start"] = fmt.Sprintf("%d", start)
	}
	if includeLabels {
		body["includeLabels"] = "yes"
	}

	var resp struct {
		apiResponse
		Domains []*DomainInfo `json:"domains"`
	}

	if err := s.client.do(ctx, "/domain/listAll", body, &resp); err != nil {
		return nil, err
	}

	return resp.Domains, nil
}

// GetNameServers retrieves the authoritative name servers for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Get%20Name%20Servers
func (s *DomainsService) GetNameServers(ctx context.Context, domain string) ([]string, error) {
	var resp struct {
		apiResponse
		NS []string `json:"ns"`
	}

	if err := s.client.do(ctx, fmt.Sprintf("/domain/getNs/%s", domain), nil, &resp); err != nil {
		return nil, err
	}

	return resp.NS, nil
}

// UpdateNameServers updates the name servers for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Update%20Name%20Servers
func (s *DomainsService) UpdateNameServers(ctx context.Context, domain string, nameservers []string) error {
	body := map[string]any{
		"ns": nameservers,
	}

	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/domain/updateNs/%s", domain), body, &resp)
}

// GetURLForwarding retrieves URL forwarding rules for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Get%20URL%20Forwarding
func (s *DomainsService) GetURLForwarding(ctx context.Context, domain string) ([]*URLForward, error) {
	var resp struct {
		apiResponse
		Forwards []*URLForward `json:"forwards"`
	}

	if err := s.client.do(ctx, fmt.Sprintf("/domain/getUrlForwarding/%s", domain), nil, &resp); err != nil {
		return nil, err
	}

	return resp.Forwards, nil
}

// AddURLForward adds a URL forwarding rule for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Add%20URL%20Forward
func (s *DomainsService) AddURLForward(ctx context.Context, domain string, forward *URLForwardRequest) error {
	body := map[string]any{
		"location":    forward.Location,
		"type":        forward.Type,
		"includePath": forward.IncludePath,
		"wildcard":    forward.Wildcard,
	}
	if forward.Subdomain != "" {
		body["subdomain"] = forward.Subdomain
	}

	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/domain/addUrlForward/%s", domain), body, &resp)
}

// DeleteURLForward removes a URL forwarding rule.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Delete%20URL%20Forward
func (s *DomainsService) DeleteURLForward(ctx context.Context, domain, recordID string) error {
	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/domain/deleteUrlForward/%s/%s", domain, recordID), nil, &resp)
}

// GetGlueRecords retrieves glue records for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Get%20Glue%20Records
func (s *DomainsService) GetGlueRecords(ctx context.Context, domain string) ([]*GlueRecord, error) {
	var resp struct {
		apiResponse
		Hosts [][]any `json:"hosts"`
	}

	if err := s.client.do(ctx, fmt.Sprintf("/domain/getGlue/%s", domain), nil, &resp); err != nil {
		return nil, err
	}

	var records []*GlueRecord
	for _, host := range resp.Hosts {
		if len(host) < 2 {
			continue
		}
		hostname, ok := host[0].(string)
		if !ok {
			continue
		}
		ips, ok := host[1].(map[string]any)
		if !ok {
			continue
		}

		record := &GlueRecord{Host: hostname}

		if v4, ok := ips["v4"].([]any); ok {
			for _, ip := range v4 {
				if s, ok := ip.(string); ok {
					record.IPv4 = append(record.IPv4, s)
				}
			}
		}
		if v6, ok := ips["v6"].([]any); ok {
			for _, ip := range v6 {
				if s, ok := ip.(string); ok {
					record.IPv6 = append(record.IPv6, s)
				}
			}
		}

		records = append(records, record)
	}

	return records, nil
}

// CreateGlueRecord creates a glue record for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Create%20Glue%20Record
func (s *DomainsService) CreateGlueRecord(ctx context.Context, domain, subdomain string, ips []string) error {
	body := map[string]any{
		"ips": ips,
	}

	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/domain/createGlue/%s/%s", domain, subdomain), body, &resp)
}

// UpdateGlueRecord updates a glue record for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Update%20Glue%20Record
func (s *DomainsService) UpdateGlueRecord(ctx context.Context, domain, subdomain string, ips []string) error {
	body := map[string]any{
		"ips": ips,
	}

	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/domain/updateGlue/%s/%s", domain, subdomain), body, &resp)
}

// DeleteGlueRecord deletes a glue record for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Delete%20Glue%20Record
func (s *DomainsService) DeleteGlueRecord(ctx context.Context, domain, subdomain string) error {
	var resp apiResponse
	return s.client.do(ctx, fmt.Sprintf("/domain/deleteGlue/%s/%s", domain, subdomain), nil, &resp)
}
