package p3100

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaxBottlesDrunk(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		numBottles  int
		numExchange int
		want        int
	}{
		{name: "test 1", numBottles: 13, numExchange: 6, want: 15},
		{name: "test 2", numBottles: 10, numExchange: 3, want: 13},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := maxBottlesDrunk(tt.numBottles, tt.numExchange)
			require.Equal(t, tt.want, got)
		})
	}
}
