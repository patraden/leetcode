package p0016

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestThreeSumClosest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{name: "test 1", nums: []int{-1, 2, 1, -4}, target: 1, want: 2},
		{name: "test 2", nums: []int{0, 0, 0}, target: 1, want: 0},
		{name: "test 3", nums: []int{-10, 10, 11, -15, 28, 16, 29}, target: 38, want: 37},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := threeSumClosest(tt.nums, tt.target)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestTwoSumClosesTwoPointers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		nums   []int
		start  int
		target int
		want   int
	}{
		{name: "test 1", nums: []int{1, 2, 5, 9}, start: 0, target: 11, want: 11},
		{name: "test 2", nums: []int{1, 2, 3}, start: 0, target: 6, want: 5},
		{name: "test 3", nums: []int{-5, 1, 10, 11}, start: 0, target: -1, want: -4},
		{name: "test 4", nums: []int{-5, 1, 10, 11, 12, 17}, start: 3, target: 30, want: 29},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := twoSumClosesTwoPointers(tt.nums, tt.start, tt.target)
			require.Equal(t, tt.want, got)
		})
	}
}
