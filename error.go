package namefully

import (
	"errors"
	"fmt"
)

// NameErrorType categorizes errors produced during name handling.
type NameErrorType int

const (
	ErrInput      NameErrorType = iota // Wrong name input
	ErrValidation                      // Fails validation rules
	ErrNotAllowed                      // Operation not allowed
	ErrUnknown                         // Unknown/unexpected error
)

// NameError is the base error type for all name-related errors.
type NameError struct {
	// Source is the input value that caused the error.
	Source string
	// Message describes what went wrong.
	Message string
	// Type categorizes this error (input, validation, not-allowed, unknown).
	Type NameErrorType
	// NameType identifies the name component that failed validation (e.g., "namon").
	NameType string
	// Operation identifies the rejected operation (populated for not-allowed errors).
	Operation string
	// Origin is the underlying error, if any (populated for unknown errors).
	Origin error
}

func (e *NameError) Error() string {
	switch e.Type {
	case ErrInput:
		return e.format("InputError")
	case ErrValidation:
		label := fmt.Sprintf("ValidationError (%s='%s')", e.NameType, e.Source)
		if e.Message != "" {
			return label + ": " + e.Message
		}
		return label
	case ErrNotAllowed:
		label := fmt.Sprintf("NotAllowedError (%s)", e.Source)
		if e.Operation != "" {
			label += " - " + e.Operation
		}
		if e.Message != "" {
			return label + ": " + e.Message
		}
		return label
	case ErrUnknown:
		return e.format("UnknownError")
	default:
		return e.format("NameError")
	}
}

func (e *NameError) format(prefix string) string {
	label := fmt.Sprintf("%s (%s)", prefix, e.Source)
	if e.Message != "" {
		return label + ": " + e.Message
	}
	return label
}

// Unwrap returns the wrapped origin error, if any.
func (e *NameError) Unwrap() error {
	return e.Origin
}

// NewInputError creates a NameError categorized as an input error.
func NewInputError(source, message string) *NameError {
	return &NameError{
		Source:  source,
		Message: message,
		Type:    ErrInput,
	}
}

// NewValidationError creates a NameError categorized as a validation error.
// nameType describes the name type that failed validation.
func NewValidationError(source, nameType, message string) *NameError {
	return &NameError{
		Source:   source,
		Message:  message,
		Type:     ErrValidation,
		NameType: nameType,
	}
}

// NewNotAllowedError creates a NameError categorized as a not-allowed error.
// operation describes the operation that was rejected.
func NewNotAllowedError(source, operation, message string) *NameError {
	return &NameError{
		Source:    source,
		Message:   message,
		Type:      ErrNotAllowed,
		Operation: operation,
	}
}

// NewUnknownError creates a NameError categorized as unknown, wrapping an
// origin error for later inspection via errors.Unwrap.
func NewUnknownError(source, message string, origin error) *NameError {
	return &NameError{
		Source:  source,
		Message: message,
		Type:    ErrUnknown,
		Origin:  origin,
	}
}

// IsInputError reports whether err (or any error in its chain) is a NameError
// with type ErrInput.
func IsInputError(err error) bool {
	var ne *NameError
	if errors.As(err, &ne) {
		return ne.Type == ErrInput
	}
	return false
}

// IsValidationError reports whether err (or any error in its chain) is a
// NameError with type ErrValidation.
func IsValidationError(err error) bool {
	var ne *NameError
	if errors.As(err, &ne) {
		return ne.Type == ErrValidation
	}
	return false
}

// IsNotAllowedError reports whether err (or any error in its chain) is a
// NameError with type ErrNotAllowed.
func IsNotAllowedError(err error) bool {
	var ne *NameError
	if errors.As(err, &ne) {
		return ne.Type == ErrNotAllowed
	}
	return false
}
