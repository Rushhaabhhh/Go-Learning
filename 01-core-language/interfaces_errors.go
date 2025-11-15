package corelang

import (
	"errors"
	"fmt"
)

// Sentinel errors checked via errors.Is across wrapped error chains.
var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized access")
)

// ValidationError is a structured error type extracted via errors.As.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on %q: %s", e.Field, e.Message)
}

// BrokenTypedNil demonstrates the classic Go interface trap: returning a typed nil
// pointer inside an error interface creates a NON-NIL interface value!
func BrokenTypedNil(shouldFail bool) error {
	var err *ValidationError
	if shouldFail {
		err = &ValidationError{Field: "email", Message: "invalid format"}
	}
	return err // BUG when shouldFail == false: interface{type: *ValidationError, data: nil} != nil
}

// SafeErrorReturn returns an explicit untyped nil when no error occurred.
func SafeErrorReturn(shouldFail bool) error {
	if shouldFail {
		return &ValidationError{Field: "email", Message: "invalid format"}
	}
	return nil
}

// WrapLookupError demonstrates %w error wrapping and multi-error joining.
func WrapLookupError(resource string, cause error) error {
	return fmt.Errorf("lookup %s: %w", resource, cause)
}
