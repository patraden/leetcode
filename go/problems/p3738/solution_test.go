package p3738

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
		{
			name: "example 1",
			nums: []int{1, 2, 3, 1, 2},
			want: 4,
		},
		{
			name: "example 2",
			nums: []int{2, 2, 2, 2, 2},
			want: 5,
		},
		{
			name: "example 3",
			nums: []int{2, 2, 2, 2, 2, 1, 2, 4, 5},
			want: 9,
		},
		{
			name: "example 4",
			nums: []int{4},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Parallel()

			got := longestSubarray(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
