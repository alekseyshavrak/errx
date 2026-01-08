package test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alekseyshavrak/errx"
)

func TestKind_String(t *testing.T) {
	tests := []struct {
		name string
		k    errx.Kind
		want string
	}{
		{
			name: "unknown",
			k:    errx.KindUnknown,
			want: "unknown",
		},
		{
			name: "validation",
			k:    errx.KindValidation,
			want: "validation",
		},
		{
			name: "unauthorized",
			k:    errx.KindUnauthorized,
			want: "unauthorized",
		},
		{
			name: "forbidden",
			k:    errx.KindForbidden,
			want: "forbidden",
		},
		{
			name: "not found",
			k:    errx.KindNotFound,
			want: "not_found",
		},
		{
			name: "conflict",
			k:    errx.KindConflict,
			want: "conflict",
		},
		{
			name: "internal",
			k:    errx.KindInternal,
			want: "internal",
		},
		{
			name: "unavailable",
			k:    errx.KindUnavailable,
			want: "unavailable",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.k.String()
			assert.Equal(t, tt.want, got)
		})
	}
}
