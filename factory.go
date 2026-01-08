package errx

import "errors"

// Wrap creates a new error with the specified type and cause.
// If cause is nil, a standard error is created.
func Wrap(kind Kind, cause error, opts ...Option) *Error {
	if cause == nil {
		cause = errors.New("nil error wrapped")
	}
	e := &Error{
		kind:  kind,
		cause: cause,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// As attempts to convert an error to type *Error.
// Returns the error and true if conversion is successful, otherwise nil and false.
func As(err error) (*Error, bool) {
	var ex *Error
	if errors.As(err, &ex) {
		return ex, true
	}
	return nil, false
}

// Normalize normalizes an error to type *Error.
// If the error is already *Error, returns it as is.
// If the error is nil, returns nil.
// Otherwise, wraps the error as internal.
func Normalize(err error) *Error {
	if err == nil {
		return nil
	}
	if ex, ok := As(err); ok {
		return ex
	}
	return Internal(err)
}
