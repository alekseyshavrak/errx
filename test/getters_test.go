package test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alekseyshavrak/errx"
)

func TestError_Op(t *testing.T) {
	tests := []struct {
		name string
		e    *errx.Error
		want string
	}{
		{
			name: "nil error",
			e:    nil,
			want: "unknown",
		},
		{
			name: "error with operation",
			e:    errx.Internal(errors.New("test"), errx.WithOp("test-op")),
			want: "test-op",
		},
		{
			name: "error without operation",
			e:    errx.Internal(errors.New("test")),
			want: "unknown",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.e.Op()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestError_PublicMessage(t *testing.T) {
	tests := []struct {
		name string
		e    *errx.Error
		want string
	}{
		{
			name: "nil error",
			e:    nil,
			want: "Unknown Error",
		},
		{
			name: "error with public message",
			e:    errx.Internal(errors.New("test"), errx.WithPublicMessage("Public message")),
			want: "Public message",
		},
		{
			name: "error without public message",
			e:    errx.Internal(errors.New("test")),
			want: "Internal Error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.e.PublicMessage()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestError_Fields(t *testing.T) {
	tests := []struct {
		name string
		e    *errx.Error
		want map[string]any
	}{
		{
			name: "nil error",
			e:    nil,
			want: nil,
		},
		{
			name: "error without fields",
			e:    errx.Internal(errors.New("test")),
			want: nil,
		},
		{
			name: "error with fields",
			e: errx.Internal(errors.New("test"),
				errx.WithField("key1", "value1"),
				errx.WithField("key2", "value2")),
			want: map[string]any{"key1": "value1", "key2": "value2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.e.Fields()
			assert.Equal(t, tt.want, got)
		})
	}
}
