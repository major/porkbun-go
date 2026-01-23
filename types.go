// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

// PingResponse is the response from the ping endpoint.
type PingResponse struct {
	// YourIP is the client's public IP address as seen by Porkbun.
	YourIP string `json:"yourIp"`
}

// apiResponse is the base structure for all API responses.
type apiResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// isSuccess returns true if the API response indicates success.
func (r *apiResponse) isSuccess() bool {
	return r.Status == "SUCCESS"
}
