package p3872

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLongestArithmetic(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{
			name: "example 1",
			nums: []int{9, 7, 5, 10, 1},
			want: 5,
		},
		{
			name: "example 2",
			nums: []int{1, 2, 6, 7},
			want: 3,
		},
		{
			name: "example 3",
			nums: []int{1, 1, 1, 1},
			want: 4,
		},
		{
			name: "example 4",
			nums: []int{1, 1, 2, 2},
			want: 3,
		},
		{
			name: "single element",
			nums: []int{5},
			want: 1,
		},
		{
			name: "two elements",
			nums: []int{1, 7},
			want: 2,
		},
		{
			name: "three elements with odd gap",
			nums: []int{0, -4, -1},
			want: 3,
		},
		{
			name: "odd gap must not bridge",
			nums: []int{2, -3, 3, 3},
			want: 3,
		},
		{
			name: "odd gap must not bridge, longer",
			nums: []int{3, 4, -2, 0, 0, -1, -1},
			want: 3,
		},
		{
			name: "odd gap must not bridge, middle",
			nums: []int{-3, 3, -2, -1, 4, 2},
			want: 3,
		},
		{
			name: "bridge with left run only, zero diff",
			nums: []int{3, 3, -4, 3, 1, 0},
			want: 4,
		},
		{
			name: "bridge with left run only, negative diff",
			nums: []int{2, 3, 1, -4, -3, 3},
			want: 4,
		},
		{
			name: "bridge with left run only, long run",
			nums: []int{1, 2, 3, 100, 5, 99},
			want: 5,
		},
		{
			name: "bridge with right run only, zero diff",
			nums: []int{3, -1, -2, -1, -1, 0},
			want: 4,
		},
		{
			name: "bridge with right run only, long run",
			nums: []int{99, 5, 100, 3, 2, 1},
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Parallel()

			got := longestArithmetic(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
