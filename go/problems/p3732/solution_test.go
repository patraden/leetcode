package p3732

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaxProduct(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nums []int
		want int64
	}{
		{name: "example 1", nums: []int{-5, 7, 0}, want: 3500000},
		{name: "example 2", nums: []int{-4, -2, -1, -3}, want: 1200000},
		{name: "example 3", nums: []int{0, 10, 0}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := maxProduct(tt.nums)
			require.Equal(t, tt.want, got)
		})
	}
}
