package p1277

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCountSquares(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		matrix [][]int
		want   int
	}{
		{
			name: "case 1",
			matrix: [][]int{
				{0, 1, 1, 1},
				{1, 1, 1, 1},
				{0, 1, 1, 1},
			},
			want: 15,
		},
		{
			name: "case 2",
			matrix: [][]int{
				{1, 0, 1},
				{1, 1, 0},
				{1, 1, 0},
			},
			want: 7,
		},
		{
			name:   "case 3",
			matrix: [][]int{{0}},
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := countSquares(tt.matrix)
			require.Equal(t, tt.want, got)
		})
	}
}
