// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"context"
)

// TLDPricing represents pricing information for a TLD.
type TLDPricing struct {
	Registration string `json:"registration"`
	Renewal      string `json:"renewal"`
	Transfer     string `json:"transfer"`
}

// GetPricing retrieves pricing information for all TLDs.
// This endpoint does not require authentication.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#Domain%20Pricing
func GetPricing(ctx context.Context) (map[string]*TLDPricing, error) {
	client := NewClient("", "")

	var resp struct {
		apiResponse
		Pricing map[string]*TLDPricing `json:"pricing"`
	}

	if err := client.doUnauthenticated(ctx, "/pricing/get", nil, &resp); err != nil {
		return nil, err
	}

	return resp.Pricing, nil
}
