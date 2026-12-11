package p0326

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsPowerOfThree(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		n    int
		want bool
	}{
		{name: "case 1", n: 3, want: true},
		{name: "case 2", n: -1, want: false},
		{name: "case 3", n: 177147, want: true},
		{name: "case 4", n: 177148, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := isPowerOfThree(tt.n)
			require.Equal(t, tt.want, got)
		})
	}
}
