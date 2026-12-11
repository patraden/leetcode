package p2419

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
			name: "test 1",
			nums: []int{1, 2, 3, 3, 2, 2},
			want: 2,
		},
		{
			name: "test 2",
			nums: []int{1, 2, 3, 4},
			want: 1,
		},
		{
			name: "test 3",
			nums: []int{3},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := longestSubarray(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
