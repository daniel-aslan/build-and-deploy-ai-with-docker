package domain

import (
	"errors"
	"testing"
)

func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *ValidationError
		want string
	}{
		{
			name: "validation error with field and message",
			err: &ValidationError{
				Field:   "email",
				Message: "invalid email format",
			},
			want: "validation error on field 'email': invalid email format",
		},
		{
			name: "validation error with empty field",
			err: &ValidationError{
				Field:   "",
				Message: "some error",
			},
			want: "validation error on field '': some error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("ValidationError.Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewValidationError(t *testing.T) {
	field := "username"
	message := "username is required"

	err := NewValidationError(field, message)

	if err.Field != field {
		t.Errorf("NewValidationError() Field = %v, want %v", err.Field, field)
	}
	if err.Message != message {
		t.Errorf("NewValidationError() Message = %v, want %v", err.Message, message)
	}
}

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *APIError
		want string
	}{
		{
			name: "API error with wrapped error",
			err: &APIError{
				StatusCode: 500,
				Message:    "Internal Server Error",
				Err:        errors.New("connection timeout"),
			},
			want: "API error (status 500): Internal Server Error - connection timeout",
		},
		{
			name: "API error without wrapped error",
			err: &APIError{
				StatusCode: 404,
				Message:    "Resource not found",
				Err:        nil,
			},
			want: "API error (status 404): Resource not found",
		},
		{
			name: "API error with empty message",
			err: &APIError{
				StatusCode: 400,
				Message:    "",
				Err:        nil,
			},
			want: "API error (status 400): ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("APIError.Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAPIError_Unwrap(t *testing.T) {
	wrappedErr := errors.New("wrapped error")
	apiErr := &APIError{
		StatusCode: 500,
		Message:    "test",
		Err:        wrappedErr,
	}

	if got := apiErr.Unwrap(); got != wrappedErr {
		t.Errorf("APIError.Unwrap() = %v, want %v", got, wrappedErr)
	}

	// Test with nil wrapped error
	apiErr2 := &APIError{
		StatusCode: 404,
		Message:    "test",
		Err:        nil,
	}

	if got := apiErr2.Unwrap(); got != nil {
		t.Errorf("APIError.Unwrap() = %v, want nil", got)
	}
}

func TestNewAPIError(t *testing.T) {
	statusCode := 503
	message := "Service Unavailable"
	wrappedErr := errors.New("database connection failed")

	err := NewAPIError(statusCode, message, wrappedErr)

	if err.StatusCode != statusCode {
		t.Errorf("NewAPIError() StatusCode = %v, want %v", err.StatusCode, statusCode)
	}
	if err.Message != message {
		t.Errorf("NewAPIError() Message = %v, want %v", err.Message, message)
	}
	if err.Err != wrappedErr {
		t.Errorf("NewAPIError() Err = %v, want %v", err.Err, wrappedErr)
	}
}

func TestDomainErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"ErrNotFound", ErrNotFound, "resource not found"},
		{"ErrInvalidInput", ErrInvalidInput, "invalid input"},
		{"ErrExternalAPI", ErrExternalAPI, "external API error"},
		{"ErrCacheError", ErrCacheError, "cache error"},
		{"ErrInternalServer", ErrInternalServer, "internal server error"},
		{"ErrValidation", ErrValidation, "validation error"},
		{"ErrTimeout", ErrTimeout, "operation timeout"},
		{"ErrRateLimitExceeded", ErrRateLimitExceeded, "rate limit exceeded"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("%s.Error() = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestErrorsAreUnique(t *testing.T) {
	// Ensure all error instances are unique
	errors := []error{
		ErrNotFound,
		ErrInvalidInput,
		ErrExternalAPI,
		ErrCacheError,
		ErrInternalServer,
		ErrValidation,
		ErrTimeout,
		ErrRateLimitExceeded,
	}

	for i := 0; i < len(errors); i++ {
		for j := i + 1; j < len(errors); j++ {
			if errors[i] == errors[j] {
				t.Errorf("Errors at index %d and %d are the same: %v", i, j, errors[i])
			}
		}
	}
}
