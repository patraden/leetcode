package p0120

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMinimumTotal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		triangle [][]int
		want     int
	}{
		{name: "Test 1", triangle: [][]int{{2}, {3, 4}, {6, 5, 7}, {4, 1, 8, 3}}, want: 11},
		{name: "Test 2", triangle: [][]int{{-10}}, want: -10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := minimumTotal(tt.triangle)
			require.Equal(t, tt.want, got)
		})
	}
}
