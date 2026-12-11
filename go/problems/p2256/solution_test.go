package p2256

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMinimumAverageDifference(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "Test1", nums: []int{2, 5, 3, 9, 5, 3}, want: 3},
		{name: "Test2", nums: []int{0}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := minimumAverageDifference(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
