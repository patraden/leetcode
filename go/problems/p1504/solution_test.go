package p1504

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNumSubmat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mat  [][]int
		want int
	}{
		{
			name: "case 1",
			mat: [][]int{
				{1, 0, 1},
				{1, 1, 0},
				{1, 1, 0},
			},
			want: 13,
		},
		{
			name: "case 2",
			mat: [][]int{
				{0, 1, 1, 0},
				{0, 1, 1, 1},
				{1, 1, 1, 0},
			},
			want: 24,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := numSubmat(tt.mat)
			require.Equal(t, tt.want, got)
		})
	}
}
