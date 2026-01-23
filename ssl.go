// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"context"
	"fmt"
)

// SSLBundle represents an SSL certificate bundle for a domain.
type SSLBundle struct {
	CertificateChain string `json:"certificatechain"`
	PrivateKey       string `json:"privatekey"`
	PublicKey        string `json:"publickey"`
}

// Retrieve retrieves the SSL certificate bundle for a domain.
//
// Porkbun API docs: https://porkbun.com/api/json/v3/documentation#SSL%20Retrieve%20Bundle%20by%20Domain
func (s *SSLService) Retrieve(ctx context.Context, domain string) (*SSLBundle, error) {
	var resp struct {
		apiResponse
		CertificateChain string `json:"certificatechain"`
		PrivateKey       string `json:"privatekey"`
		PublicKey        string `json:"publickey"`
	}

	if err := s.client.do(ctx, fmt.Sprintf("/ssl/retrieve/%s", domain), nil, &resp); err != nil {
		return nil, err
	}

	return &SSLBundle{
		CertificateChain: resp.CertificateChain,
		PrivateKey:       resp.PrivateKey,
		PublicKey:        resp.PublicKey,
	}, nil
}
