package errx

// Validation creates a validation error.
func Validation(err error, opts ...Option) *Error {
	return Wrap(kindValidation, err, opts...)
}

// Unauthorized creates an authentication error.
func Unauthorized(err error, opts ...Option) *Error {
	return Wrap(kindUnauthorized, err, opts...)
}

// Forbidden creates an access error.
func Forbidden(err error, opts ...Option) *Error {
	return Wrap(kindForbidden, err, opts...)
}

// NotFound creates a "not found" error.
func NotFound(err error, opts ...Option) *Error {
	return Wrap(kindNotFound, err, opts...)
}

// Conflict creates a conflict error.
func Conflict(err error, opts ...Option) *Error {
	return Wrap(kindConflict, err, opts...)
}

// Unavailable creates a "service unavailable" error.
func Unavailable(err error, opts ...Option) *Error {
	return Wrap(kindUnavailable, err, opts...)
}

// Internal creates an internal error.
func Internal(err error, opts ...Option) *Error {
	return Wrap(kindInternal, err, opts...)
}
