package p2348

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestZeroFilledSubarray(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int64
	}{
		{name: "case 1", nums: []int{1, 3, 0, 0, 2, 0, 0, 4}, want: 6},
		{name: "case 2", nums: []int{0, 0, 0, 2, 0, 0}, want: 9},
		{name: "case 3", nums: []int{2, 10, 2019}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := zeroFilledSubarray(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
