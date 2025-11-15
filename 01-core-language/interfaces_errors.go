package corelang

import (
	"errors"
	"fmt"
	"time"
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

// ServiceConfig demonstrates the idiomatic Go Functional Options pattern.
type ServiceConfig struct {
	Addr         string
	ReadTimeout  time.Duration
	MaxConns     int
	EnableMetric bool
}

// Option mutates a ServiceConfig cleanly without telescoping constructors.
type Option func(*ServiceConfig) error

func WithAddr(addr string) Option {
	return func(c *ServiceConfig) error {
		if addr == "" {
			return &ValidationError{Field: "addr", Message: "must not be empty"}
		}
		c.Addr = addr
		return nil
	}
}

func WithReadTimeout(d time.Duration) Option {
	return func(c *ServiceConfig) error {
		if d <= 0 {
			return &ValidationError{Field: "read_timeout", Message: "must be positive"}
		}
		c.ReadTimeout = d
		return nil
	}
}

func WithMaxConns(n int) Option {
	return func(c *ServiceConfig) error {
		if n <= 0 {
			return &ValidationError{Field: "max_conns", Message: "must be > 0"}
		}
		c.MaxConns = n
		return nil
	}
}

func WithMetrics(enabled bool) Option {
	return func(c *ServiceConfig) error {
		c.EnableMetric = enabled
		return nil
	}
}

// NewServiceConfig applies defaults and validates all provided options,
// collecting all validation failures via errors.Join.
func NewServiceConfig(opts ...Option) (*ServiceConfig, error) {
	cfg := &ServiceConfig{
		Addr:        ":8080",
		ReadTimeout: 5 * time.Second,
		MaxConns:    128,
	}
	var errs []error
	for _, opt := range opts {
		if err := opt(cfg); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return cfg, nil
}
