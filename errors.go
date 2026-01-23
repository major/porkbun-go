// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"errors"
	"fmt"
)

// Error is the base error type for all Porkbun API errors.
// Use errors.As to extract detailed error information.
type Error struct {
	// Status is the status string from the API response (e.g., "ERROR").
	Status string

	// Message is the human-readable error message from the API.
	Message string

	// StatusCode is the HTTP status code, if available.
	StatusCode int
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.StatusCode != 0 {
		return fmt.Sprintf("porkbun: %s (HTTP %d)", e.Message, e.StatusCode)
	}
	return fmt.Sprintf("porkbun: %s", e.Message)
}

// AuthenticationError indicates invalid or missing API credentials.
type AuthenticationError struct {
	Err *Error
}

func (e *AuthenticationError) Error() string { return e.Err.Error() }

// NotFoundError indicates the requested resource was not found.
type NotFoundError struct {
	Err *Error
}

func (e *NotFoundError) Error() string { return e.Err.Error() }

// RateLimitError indicates the API rate limit was exceeded.
type RateLimitError struct {
	Err *Error

	// RetryAfter is the duration to wait before retrying, if provided by the API.
	RetryAfter float64
}

func (e *RateLimitError) Error() string { return e.Err.Error() }

// ValidationError indicates invalid input data.
type ValidationError struct {
	Err *Error

	// Field is the name of the invalid field, if known.
	Field string
}

func (e *ValidationError) Error() string { return e.Err.Error() }

// Sentinel errors for use with errors.Is.
var (
	// ErrAuthentication is returned when API credentials are invalid.
	ErrAuthentication = errors.New("porkbun: authentication failed")

	// ErrNotFound is returned when a resource is not found.
	ErrNotFound = errors.New("porkbun: resource not found")

	// ErrRateLimit is returned when the API rate limit is exceeded.
	ErrRateLimit = errors.New("porkbun: rate limit exceeded")

	// ErrValidation is returned when input validation fails.
	ErrValidation = errors.New("porkbun: validation failed")
)

// Is enables errors.Is() to match against sentinel errors.
func (e *AuthenticationError) Is(target error) bool {
	return target == ErrAuthentication
}

// Is enables errors.Is() to match against sentinel errors.
func (e *NotFoundError) Is(target error) bool {
	return target == ErrNotFound
}

// Is enables errors.Is() to match against sentinel errors.
func (e *RateLimitError) Is(target error) bool {
	return target == ErrRateLimit
}

// Is enables errors.Is() to match against sentinel errors.
func (e *ValidationError) Is(target error) bool {
	return target == ErrValidation
}

// Unwrap returns the underlying Error for use with errors.Unwrap.
func (e *AuthenticationError) Unwrap() error { return e.Err }

// Unwrap returns the underlying Error for use with errors.Unwrap.
func (e *NotFoundError) Unwrap() error { return e.Err }

// Unwrap returns the underlying Error for use with errors.Unwrap.
func (e *RateLimitError) Unwrap() error { return e.Err }

// Unwrap returns the underlying Error for use with errors.Unwrap.
func (e *ValidationError) Unwrap() error { return e.Err }
