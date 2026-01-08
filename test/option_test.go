package test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alekseyshavrak/errx"
)

func TestWithOp(t *testing.T) {
	op := "test-operation"
	option := errx.WithOp(op)

	e := &errx.Error{}
	option(e)

	assert.Equal(t, op, e.Op())
}

func TestWithPublicMessage(t *testing.T) {
	msg := "public error message"
	option := errx.WithPublicMessage(msg)

	e := &errx.Error{}
	option(e)

	assert.Equal(t, msg, e.PublicMessage())
}

func TestWithField(t *testing.T) {
	key := "test-key"
	value := "test-value"
	option := errx.WithField(key, value)

	e := &errx.Error{}
	option(e)

	fields := e.Fields()
	assert.NotNil(t, fields)
	assert.Equal(t, value, fields[key])
}

func TestWithField_NilError(t *testing.T) {
	option := errx.WithField("key", "value")

	var e *errx.Error = nil
	option(e) // Should not panic

	assert.True(t, true) // If we reach here, no panic occurred
}

func TestWithField_MultipleFields(t *testing.T) {
	e := &errx.Error{}

	option1 := errx.WithField("field1", "value1")
	option2 := errx.WithField("field2", "value2")

	option1(e)
	option2(e)

	fields := e.Fields()
	assert.Equal(t, 2, len(fields))
	assert.Equal(t, "value1", fields["field1"])
	assert.Equal(t, "value2", fields["field2"])
}
