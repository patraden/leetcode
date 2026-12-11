package p3741

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMinimumDistance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "Test1", nums: []int{1, 2, 1, 1, 3}, want: 6},
		{name: "Test2", nums: []int{1, 1, 2, 3, 2, 1, 2}, want: 8},
		{name: "Test3", nums: []int{1}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := minimumDistance(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
