package test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alekseyshavrak/errx"
)

func TestError_Is(t *testing.T) {
	type args struct {
		target error
	}
	tests := []struct {
		name string
		e    *errx.Error
		args args
		want bool
	}{
		{
			name: "nil error",
			e:    nil,
			args: args{target: errx.ErrInternal},
			want: false,
		},
		{
			name: "same error type",
			e:    errx.Internal(errors.New("test")),
			args: args{target: errx.ErrInternal},
			want: true,
		},
		{
			name: "different error type",
			e:    errx.Internal(errors.New("test")),
			args: args{target: errx.ErrValidation},
			want: false,
		},
		{
			name: "non-kind target error",
			e:    errx.Internal(errors.New("test")),
			args: args{target: errors.New("test")},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.e.Is(tt.args.target)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestError_Error(t *testing.T) {
	tests := []struct {
		name string
		e    *errx.Error
		want string
	}{
		{
			name: "nil error",
			e:    nil,
			want: "<nil>",
		},
		{
			name: "error with cause",
			e:    errx.Internal(errors.New("cause error")),
			want: "cause error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.e.Error()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestError_Unwrap(t *testing.T) {
	cause := errors.New("cause error")
	e := errx.Internal(cause)

	got := e.Unwrap()
	assert.Equal(t, cause, got)
}

func TestError_Kind(t *testing.T) {
	e := errx.Internal(errors.New("test"))
	got := e.Kind()
	assert.Equal(t, errx.KindInternal, got)
}
