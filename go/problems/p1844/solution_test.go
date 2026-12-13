package p1844

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReplaceDigits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		want string
	}{
		{name: "example 1", s: "a1c1e1", want: "abcdef"},
		{name: "example 2", s: "a1b2c3d4e", want: "abbdcfdhe"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := replaceDigits(tt.s)
			require.Equal(t, tt.want, got)
		})
	}
}
