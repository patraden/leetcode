package p0611

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTriangleNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "Test 1", nums: []int{2, 2, 3, 4}, want: 3},
		{name: "Test 2", nums: []int{4, 2, 3, 4}, want: 4},
		{name: "Test 3", nums: []int{2, 2, 2, 2}, want: 4},
		{name: "Test 4", nums: []int{4, 2, 2}, want: 0},
		{name: "Test 5", nums: []int{4, 3, 2}, want: 1},
		{name: "Test 6", nums: []int{48, 66, 61, 46, 94, 75}, want: 19},
		{name: "Test 7", nums: []int{1, 2, 3, 4, 5, 6}, want: 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := triangleNumber(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
