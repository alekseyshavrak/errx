package test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alekseyshavrak/errx"
)

func TestWrap(t *testing.T) {
	cause := errors.New("test error")
	tests := []struct {
		name      string
		kind      errx.Kind
		cause     error
		opts      []errx.Option
		wantKind  errx.Kind
		wantCause error
	}{
		{
			name:      "wrap with cause",
			kind:      errx.KindInternal,
			cause:     cause,
			wantKind:  errx.KindInternal,
			wantCause: cause,
		},
		{
			name:      "wrap with nil cause",
			kind:      errx.KindInternal,
			cause:     nil,
			wantKind:  errx.KindInternal,
			wantCause: errors.New("nil error wrapped"),
		},
		{
			name:      "wrap with options",
			kind:      errx.KindValidation,
			cause:     cause,
			opts:      []errx.Option{errx.WithOp("test-op")},
			wantKind:  errx.KindValidation,
			wantCause: cause,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := errx.Wrap(tt.kind, tt.cause, tt.opts...)
			assert.Equal(t, tt.wantKind, got.Kind())
			if tt.cause == nil {
				assert.Contains(t, got.Error(), "nil error wrapped")
			} else {
				assert.Equal(t, tt.wantCause, got.Unwrap())
			}
		})
	}
}

func TestAs(t *testing.T) {
	err := errx.Internal(errors.New("test"))
	tests := []struct {
		name   string
		err    error
		want   *errx.Error
		wantOk bool
	}{
		{
			name:   "errx error",
			err:    err,
			want:   err,
			wantOk: true,
		},
		{
			name:   "standard error",
			err:    errors.New("test"),
			want:   nil,
			wantOk: false,
		},
		{
			name:   "nil error",
			err:    nil,
			want:   nil,
			wantOk: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := errx.As(tt.err)
			assert.Equal(t, tt.wantOk, ok)
			if tt.wantOk {
				assert.Equal(t, tt.want, got)
			} else {
				assert.Nil(t, got)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	errxErr := errx.Internal(errors.New("test"))
	stdErr := errors.New("standard error")
	tests := []struct {
		name string
		err  error
		want *errx.Error
	}{
		{
			name: "nil error",
			err:  nil,
			want: nil,
		},
		{
			name: "errx error",
			err:  errxErr,
			want: errxErr,
		},
		{
			name: "standard error",
			err:  stdErr,
			want: errx.Internal(stdErr),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := errx.Normalize(tt.err)
			if tt.want == nil {
				assert.Nil(t, got)
			} else if tt.err == stdErr {
				// For standard error, it should be wrapped as internal
				assert.Equal(t, errx.KindInternal, got.Kind())
				assert.Equal(t, stdErr, got.Unwrap())
			} else {
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
