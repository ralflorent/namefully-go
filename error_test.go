package namefully

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestNewInputError(t *testing.T) {
	err := NewInputError("parser", "bad input")
	if err.Type != ErrInput {
		t.Errorf("Type = %v, want ErrInput", err.Type)
	}
	if err.Source != "parser" {
		t.Errorf("Source = %q, want %q", err.Source, "parser")
	}
	if err.Message != "bad input" {
		t.Errorf("Message = %q, want %q", err.Message, "bad input")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "InputError") {
		t.Errorf("Error() = %q, should contain %q", errStr, "InputError")
	}
	if !strings.Contains(errStr, "parser") {
		t.Errorf("Error() = %q, should contain source %q", errStr, "parser")
	}
	if !strings.Contains(errStr, "bad input") {
		t.Errorf("Error() = %q, should contain message %q", errStr, "bad input")
	}
}

func TestNewValidationError(t *testing.T) {
	err := NewValidationError("John", "firstName", "too short")
	if err.Type != ErrValidation {
		t.Errorf("Type = %v, want ErrValidation", err.Type)
	}
	if err.NameType != "firstName" {
		t.Errorf("NameType = %q, want %q", err.NameType, "firstName")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "ValidationError") {
		t.Errorf("Error() = %q, should contain %q", errStr, "ValidationError")
	}
	if !strings.Contains(errStr, "firstName") {
		t.Errorf("Error() = %q, should contain nameType %q", errStr, "firstName")
	}
}

func TestNewNotAllowedError(t *testing.T) {
	err := NewNotAllowedError("fullname", "shorten", "not permitted")
	if err.Type != ErrNotAllowed {
		t.Errorf("Type = %v, want ErrNotAllowed", err.Type)
	}
	if err.Operation != "shorten" {
		t.Errorf("Operation = %q, want %q", err.Operation, "shorten")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "NotAllowedError") {
		t.Errorf("Error() = %q, should contain %q", errStr, "NotAllowedError")
	}
	if !strings.Contains(errStr, "shorten") {
		t.Errorf("Error() = %q, should contain operation %q", errStr, "shorten")
	}
}

func TestNewNotAllowedError_NoOperation(t *testing.T) {
	err := NewNotAllowedError("fullname", "", "not permitted")
	errStr := err.Error()
	if !strings.Contains(errStr, "NotAllowedError") {
		t.Errorf("Error() = %q, should contain %q", errStr, "NotAllowedError")
	}
	if !strings.Contains(errStr, "not permitted") {
		t.Errorf("Error() = %q, should contain message", errStr)
	}
}

func TestNewUnknownError(t *testing.T) {
	origin := fmt.Errorf("disk failure")
	err := NewUnknownError("builder", "unexpected", origin)
	if err.Type != ErrUnknown {
		t.Errorf("Type = %v, want ErrUnknown", err.Type)
	}
	if err.Origin != origin {
		t.Errorf("Origin = %v, want %v", err.Origin, origin)
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "UnknownError") {
		t.Errorf("Error() = %q, should contain %q", errStr, "UnknownError")
	}
}

func TestNameError_Unwrap(t *testing.T) {
	origin := fmt.Errorf("root cause")
	err := NewUnknownError("src", "msg", origin)
	if unwrapped := err.Unwrap(); unwrapped != origin {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, origin)
	}

	inputErr := NewInputError("src", "msg")
	if unwrapped := inputErr.Unwrap(); unwrapped != nil {
		t.Errorf("Unwrap() on input error = %v, want nil", unwrapped)
	}
}

func TestIsInputError(t *testing.T) {
	err := NewInputError("src", "msg")
	if !IsInputError(err) {
		t.Error("IsInputError returned false for input error")
	}
	if IsInputError(NewValidationError("s", "t", "m")) {
		t.Error("IsInputError returned true for validation error")
	}
	if IsInputError(fmt.Errorf("plain error")) {
		t.Error("IsInputError returned true for plain error")
	}
}

func TestIsValidationError(t *testing.T) {
	err := NewValidationError("src", "firstName", "msg")
	if !IsValidationError(err) {
		t.Error("IsValidationError returned false for validation error")
	}
	if IsValidationError(NewInputError("s", "m")) {
		t.Error("IsValidationError returned true for input error")
	}
}

func TestIsNotAllowedError(t *testing.T) {
	err := NewNotAllowedError("src", "op", "msg")
	if !IsNotAllowedError(err) {
		t.Error("IsNotAllowedError returned false for not-allowed error")
	}
	if IsNotAllowedError(NewInputError("s", "m")) {
		t.Error("IsNotAllowedError returned true for input error")
	}
}

func TestNameError_WrappedIsInputError(t *testing.T) {
	inner := NewInputError("inner", "msg")
	wrapped := fmt.Errorf("wrapped: %w", inner)
	if !IsInputError(wrapped) {
		t.Error("IsInputError should detect wrapped input error")
	}
}

func TestErrorsAs_NameError(t *testing.T) {
	err := NewValidationError("name", "firstName", "invalid")
	var ne *NameError
	if !errors.As(err, &ne) {
		t.Fatal("errors.As failed to match *NameError")
	}
	if ne.Type != ErrValidation {
		t.Errorf("matched error Type = %v, want ErrValidation", ne.Type)
	}
}

func TestNameError_EmptyMessage(t *testing.T) {
	tests := []struct {
		name string
		err  *NameError
	}{
		{"input", NewInputError("src", "")},
		{"validation", NewValidationError("src", "firstName", "")},
		{"notAllowed", NewNotAllowedError("src", "op", "")},
		{"unknown", NewUnknownError("src", "", nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errStr := tt.err.Error()
			if errStr == "" {
				t.Error("Error() returned empty string")
			}
		})
	}
}
