// Copyright 2025 Major Hayden
// SPDX-License-Identifier: Apache-2.0

package porkbun

import (
	"errors"
	"testing"
)

func TestError_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        *Error
		wantSubstr string
	}{
		{
			name:       "with status code",
			err:        &Error{Message: "something failed", StatusCode: 404},
			wantSubstr: "HTTP 404",
		},
		{
			name:       "without status code",
			err:        &Error{Message: "something failed", StatusCode: 0},
			wantSubstr: "porkbun: something failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.err.Error()
			if !containsAny(got, tt.wantSubstr) {
				t.Errorf("Error() = %q, want to contain %q", got, tt.wantSubstr)
			}
		})
	}
}

func TestAuthenticationError_Error(t *testing.T) {
	t.Parallel()

	err := &AuthenticationError{Err: &Error{Message: "invalid api key", StatusCode: 401}}
	got := err.Error()
	if !containsAny(got, "invalid api key") {
		t.Errorf("Error() = %q, want to contain 'invalid api key'", got)
	}
}

func TestNotFoundError_Error(t *testing.T) {
	t.Parallel()

	err := &NotFoundError{Err: &Error{Message: "not found", StatusCode: 404}}
	got := err.Error()
	if !containsAny(got, "not found") {
		t.Errorf("Error() = %q, want to contain 'not found'", got)
	}
}

func TestRateLimitError_Error(t *testing.T) {
	t.Parallel()

	err := &RateLimitError{Err: &Error{Message: "rate limit exceeded", StatusCode: 429}}
	got := err.Error()
	if !containsAny(got, "rate limit") {
		t.Errorf("Error() = %q, want to contain 'rate limit'", got)
	}
}

func TestValidationError_Error(t *testing.T) {
	t.Parallel()

	err := &ValidationError{Err: &Error{Message: "invalid TTL"}, Field: "ttl"}
	got := err.Error()
	if !containsAny(got, "invalid TTL") {
		t.Errorf("Error() = %q, want to contain 'invalid TTL'", got)
	}
}

func TestAuthenticationError_Is(t *testing.T) {
	t.Parallel()

	err := &AuthenticationError{Err: &Error{Message: "invalid api key"}}
	if !errors.Is(err, ErrAuthentication) {
		t.Error("expected errors.Is(err, ErrAuthentication) to be true")
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("expected errors.Is(err, ErrNotFound) to be false")
	}
}

func TestNotFoundError_Is(t *testing.T) {
	t.Parallel()

	err := &NotFoundError{Err: &Error{Message: "not found"}}
	if !errors.Is(err, ErrNotFound) {
		t.Error("expected errors.Is(err, ErrNotFound) to be true")
	}
	if errors.Is(err, ErrAuthentication) {
		t.Error("expected errors.Is(err, ErrAuthentication) to be false")
	}
}

func TestRateLimitError_Is(t *testing.T) {
	t.Parallel()

	err := &RateLimitError{Err: &Error{Message: "rate limit"}}
	if !errors.Is(err, ErrRateLimit) {
		t.Error("expected errors.Is(err, ErrRateLimit) to be true")
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("expected errors.Is(err, ErrNotFound) to be false")
	}
}

func TestValidationError_Is(t *testing.T) {
	t.Parallel()

	err := &ValidationError{Err: &Error{Message: "invalid"}, Field: "ttl"}
	if !errors.Is(err, ErrValidation) {
		t.Error("expected errors.Is(err, ErrValidation) to be true")
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("expected errors.Is(err, ErrNotFound) to be false")
	}
}

func TestAuthenticationError_Unwrap(t *testing.T) {
	t.Parallel()

	inner := &Error{Message: "invalid api key", StatusCode: 401}
	err := &AuthenticationError{Err: inner}

	unwrapped := err.Unwrap()
	if unwrapped != inner {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, inner)
	}

	var baseErr *Error
	if !errors.As(err, &baseErr) {
		t.Error("expected errors.As to find *Error")
	}
	if baseErr.StatusCode != 401 {
		t.Errorf("expected StatusCode 401, got %d", baseErr.StatusCode)
	}
}

func TestNotFoundError_Unwrap(t *testing.T) {
	t.Parallel()

	inner := &Error{Message: "not found", StatusCode: 404}
	err := &NotFoundError{Err: inner}

	unwrapped := err.Unwrap()
	if unwrapped != inner {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, inner)
	}
}

func TestRateLimitError_Unwrap(t *testing.T) {
	t.Parallel()

	inner := &Error{Message: "rate limit", StatusCode: 429}
	err := &RateLimitError{Err: inner, RetryAfter: 30.0}

	unwrapped := err.Unwrap()
	if unwrapped != inner {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, inner)
	}
}

func TestValidationError_Unwrap(t *testing.T) {
	t.Parallel()

	inner := &Error{Message: "invalid TTL"}
	err := &ValidationError{Err: inner, Field: "ttl"}

	unwrapped := err.Unwrap()
	if unwrapped != inner {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, inner)
	}
}

func TestErrorsAs_AllTypes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{"AuthenticationError", &AuthenticationError{Err: &Error{Message: "auth"}}},
		{"NotFoundError", &NotFoundError{Err: &Error{Message: "not found"}}},
		{"RateLimitError", &RateLimitError{Err: &Error{Message: "rate limit"}}},
		{"ValidationError", &ValidationError{Err: &Error{Message: "invalid"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var baseErr *Error
			if !errors.As(tt.err, &baseErr) {
				t.Error("expected errors.As to find *Error via Unwrap")
			}
		})
	}
}
