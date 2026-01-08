package test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alekseyshavrak/errx"
)

func TestFields(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want map[string]any
	}{
		{
			name: "nil error",
			err:  nil,
			want: nil,
		},
		{
			name: "errx error without fields",
			err:  errx.Internal(errors.New("test")),
			want: nil,
		},
		{
			name: "errx error with fields",
			err:  errx.Internal(errors.New("test"), errx.WithField("key1", "value1"), errx.WithField("key2", "value2")),
			want: map[string]any{"key1": "value1", "key2": "value2"},
		},
		{
			name: "standard error",
			err:  errors.New("standard error"),
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := errx.Fields(tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}
