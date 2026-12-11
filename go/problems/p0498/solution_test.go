package p0498

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFindDiagonalOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mat  [][]int
		want []int
	}{
		{
			name: "3x3 square matrix",
			mat: [][]int{
				{1, 2, 3},
				{4, 5, 6},
				{7, 8, 9},
			},
			want: []int{1, 2, 4, 7, 5, 3, 6, 8, 9},
		},
		{
			name: "2x2 square matrix",
			mat: [][]int{
				{1, 2},
				{3, 4},
			},
			want: []int{1, 2, 3, 4},
		},
		{
			name: "3x4 rectangular matrix",
			mat: [][]int{
				{1, 2, 3, 5},
				{4, 5, 6, 7},
				{7, 8, 9, 10},
			},
			want: []int{1, 2, 4, 7, 5, 3, 5, 6, 8, 9, 7, 10},
		},
		{
			name: "single row matrix",
			mat: [][]int{
				{1, 2, 3, 5},
			},
			want: []int{1, 2, 3, 5},
		},
		{
			name: "single column matrix",
			mat: [][]int{
				{1},
				{20},
				{3},
			},
			want: []int{1, 20, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := findDiagonalOrder(tt.mat)
			require.Equal(t, tt.want, got)
		})
	}
}
