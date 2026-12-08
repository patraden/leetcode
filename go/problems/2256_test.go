package problems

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
		{"Test1", []int{2, 5, 3, 9, 5, 3}, 3},
		{"Test2", []int{0}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := minimumAverageDifference(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}

}
