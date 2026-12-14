package p2088

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCountPyramids(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		grid [][]int
		want int
	}{
		{
			name: "example 1",
			grid: [][]int{{0, 1, 1, 0}, {1, 1, 1, 1}},
			want: 2,
		},
		{
			name: "example 2",
			grid: [][]int{{1, 1, 1}, {1, 1, 1}},
			want: 2,
		},
		{
			name: "example 3",
			grid: [][]int{{1, 1, 1, 1, 0}, {1, 1, 1, 1, 1}, {1, 1, 1, 1, 1}, {0, 1, 0, 0, 1}},
			want: 13,
		},
		{
			name: "example 4",
			grid: [][]int{{0, 1, 1, 1, 0}, {1, 1, 1, 1, 1}, {1, 1, 1, 1, 1}, {1, 0, 1, 0, 1}},
			want: 13,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := countPyramids(tt.grid)
			require.Equal(t, tt.want, got)
		})
	}
}
