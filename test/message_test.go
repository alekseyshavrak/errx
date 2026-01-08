package test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alekseyshavrak/errx"
)

func TestPublicMessage(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "nil error",
			err:  nil,
			want: "",
		},
		{
			name: "errx error with public message",
			err:  errx.Internal(errors.New("test"), errx.WithPublicMessage("Public message")),
			want: "Public message",
		},
		{
			name: "errx error without public message",
			err:  errx.Internal(errors.New("test")),
			want: "Internal Error",
		},
		{
			name: "standard error",
			err:  errors.New("standard error"),
			want: "Internal Error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := errx.PublicMessage(tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestOp(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "nil error",
			err:  nil,
			want: "",
		},
		{
			name: "errx error with operation",
			err:  errx.Internal(errors.New("test"), errx.WithOp("test-op")),
			want: "test-op",
		},
		{
			name: "errx error without operation",
			err:  errx.Internal(errors.New("test")),
			want: "unknown",
		},
		{
			name: "standard error",
			err:  errors.New("standard error"),
			want: "unknown",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := errx.Op(tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}
