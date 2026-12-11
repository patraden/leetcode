package p1317

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetNoZeroIntegers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		n    int
	}{
		{name: "case 1", n: 214},
		{name: "case 2", n: 101},
		{name: "case 3", n: 69},
		{name: "case 4", n: 1013728173106},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := getNoZeroIntegers(tt.n)
			require.Equal(t, tt.n, got[0]+got[1])
		})
	}
}
