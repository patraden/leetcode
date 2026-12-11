package p2221

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTriangularSum(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "Test1", nums: []int{1, 2, 3, 4, 5}, want: 8},
		{name: "Test2", nums: []int{5}, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := triangularSum(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
