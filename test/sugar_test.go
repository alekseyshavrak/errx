package test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alekseyshavrak/errx"
)

func TestValidation(t *testing.T) {
	cause := errors.New("validation error")
	e := errx.Validation(cause)

	assert.Equal(t, errx.KindValidation, e.Kind())
	assert.Equal(t, cause, e.Unwrap())
}

func TestUnauthorized(t *testing.T) {
	cause := errors.New("unauthorized error")
	e := errx.Unauthorized(cause)

	assert.Equal(t, errx.KindUnauthorized, e.Kind())
	assert.Equal(t, cause, e.Unwrap())
}

func TestForbidden(t *testing.T) {
	cause := errors.New("forbidden error")
	e := errx.Forbidden(cause)

	assert.Equal(t, errx.KindForbidden, e.Kind())
	assert.Equal(t, cause, e.Unwrap())
}

func TestNotFound(t *testing.T) {
	cause := errors.New("not found error")
	e := errx.NotFound(cause)

	assert.Equal(t, errx.KindNotFound, e.Kind())
	assert.Equal(t, cause, e.Unwrap())
}

func TestConflict(t *testing.T) {
	cause := errors.New("conflict error")
	e := errx.Conflict(cause)

	assert.Equal(t, errx.KindConflict, e.Kind())
	assert.Equal(t, cause, e.Unwrap())
}

func TestUnavailable(t *testing.T) {
	cause := errors.New("unavailable error")
	e := errx.Unavailable(cause)

	assert.Equal(t, errx.KindUnavailable, e.Kind())
	assert.Equal(t, cause, e.Unwrap())
}

func TestInternal(t *testing.T) {
	cause := errors.New("internal error")
	e := errx.Internal(cause)

	assert.Equal(t, errx.KindInternal, e.Kind())
	assert.Equal(t, cause, e.Unwrap())
}

func TestSugarWithOptions(t *testing.T) {
	cause := errors.New("test error")
	e := errx.Internal(cause,
		errx.WithOp("test-op"),
		errx.WithPublicMessage("Public message"),
		errx.WithField("key", "value"))

	assert.Equal(t, errx.KindInternal, e.Kind())
	assert.Equal(t, cause, e.Unwrap())
	assert.Equal(t, "test-op", e.Op())
	assert.Equal(t, "Public message", e.PublicMessage())

	fields := e.Fields()
	assert.Equal(t, "value", fields["key"])
}
