package errx

import (
	"errors"
	"fmt"
)

// Predefined errors for type checking.
var (
	ErrValidation   error = kindTarget{kindValidation}   // Validation error
	ErrUnauthorized error = kindTarget{kindUnauthorized} // Authentication error
	ErrForbidden    error = kindTarget{kindForbidden}    // Access error
	ErrNotFound     error = kindTarget{kindNotFound}     // Resource not found
	ErrConflict     error = kindTarget{kindConflict}     // Conflict error
	ErrInternal     error = kindTarget{kindInternal}     // Internal error
	ErrUnavailable  error = kindTarget{kindUnavailable}  // Service unavailable
)

// Error represents a typed error.
type Error struct {
	kind      Kind
	op        string
	publicMsg string
	cause     error
	fields    map[string]any
}

// Is checks if target is an error of the same type as e.
func (e *Error) Is(target error) bool {
	if e == nil {
		return false
	}
	var t kindTarget
	ok := errors.As(target, &t)
	return ok && e.kind == t.k
}

// Error returns string representation of the error.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.cause == nil {
		return fmt.Sprintf("errx: %s", e.kind.String())
	}

	return e.cause.Error()
}

// Unwrap returns the inner error.
func (e *Error) Unwrap() error {
	return e.cause
}

// Kind returns the error type.
func (e *Error) Kind() Kind {
	return e.kind
}
