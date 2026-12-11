package p1792

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaxAverageRatio(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		classes       [][]int
		extraStudents int
		want          float64
	}{
		{
			name:          "test 1",
			classes:       [][]int{{1, 2}, {3, 5}, {2, 2}},
			extraStudents: 2,
			want:          0.78333,
		},
		{
			name:          "test 2",
			classes:       [][]int{{2, 4}, {3, 9}, {4, 5}, {2, 10}},
			extraStudents: 4,
			want:          0.53485,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := maxAverageRatio(tt.classes, tt.extraStudents)
			require.InDelta(t, tt.want, got, 1e-5)
		})
	}
}
