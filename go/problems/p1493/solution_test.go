package p1493

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLongestSubarray(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "case 1", nums: []int{1, 1, 0, 1}, want: 3},
		{name: "case 2", nums: []int{0, 1, 1, 1, 0, 1, 1, 0, 1}, want: 5},
		{name: "case 3", nums: []int{1, 1, 1}, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := longestSubarray(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
