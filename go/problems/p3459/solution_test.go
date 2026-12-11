package p3459

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLenOfVDiagonal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		grid [][]int
		want int
	}{
		{
			name: "Example1",
			grid: [][]int{
				{2, 2, 1, 2, 2},
				{2, 0, 2, 2, 0},
				{2, 0, 1, 1, 0},
				{1, 0, 2, 2, 2},
				{2, 0, 0, 2, 2},
			},
			want: 5,
		},
		{
			name: "Example2",
			grid: [][]int{
				{2, 2, 2, 2, 2},
				{2, 0, 2, 2, 0},
				{2, 0, 1, 1, 0},
				{1, 0, 2, 2, 2},
				{2, 0, 0, 2, 2},
			},
			want: 4,
		},
		{
			name: "Example3",
			grid: [][]int{
				{1, 2, 2, 2, 2},
				{2, 2, 2, 2, 0},
				{2, 0, 0, 0, 0},
				{0, 0, 2, 2, 2},
				{2, 0, 0, 2, 0},
			},
			want: 5,
		},
		{
			name: "Example4",
			grid: [][]int{
				{2, 2, 2, 2, 2},
				{1, 2, 0, 2, 2},
			},
			want: 3,
		},
		{
			name: "Example5",
			grid: [][]int{
				{0, 2, 0},
				{0, 2, 0},
			},
			want: 0,
		},
		{
			name: "Example6",
			grid: [][]int{
				{2, 2, 0, 2, 0, 2, 0},
				{1, 2, 2, 1, 0, 2, 0},
			},
			want: 2,
		},
		{
			name: "Example7",
			grid: [][]int{
				{1, 0, 1, 2, 2, 1, 2},
				{0, 1, 2, 1, 2, 0, 0},
				{1, 0, 1, 1, 0, 0, 2},
			},
			want: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := lenOfVDiagonal(tt.grid)
			require.Equal(t, tt.want, got)
		})
	}
}
