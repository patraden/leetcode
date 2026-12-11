package p3005

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaxFrequencyElements(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "test 1", nums: []int{1, 2, 2, 3, 1, 4}, want: 4},
		{name: "test 2", nums: []int{1, 2, 3, 4, 5}, want: 5},
		{name: "test 3", nums: []int{}, want: 0},
		{name: "test 4", nums: []int{4, 4, 4, 3, 7, 1, 8, 3, 1, 6, 6, 6}, want: 6},
		{name: "test 5", nums: []int{4, 4, 4, 4}, want: 4},
		{name: "test 6", nums: []int{100}, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := maxFrequencyElements(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
