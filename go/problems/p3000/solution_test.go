package p3000

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAreaOfMaxDiagonal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		dimensions [][]int
		want       int
	}{
		{name: "case 1", dimensions: [][]int{{9, 3}, {8, 6}}, want: 48},
		{name: "case 2", dimensions: [][]int{{3, 4}, {4, 3}}, want: 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := areaOfMaxDiagonal(tt.dimensions)
			require.Equal(t, tt.want, got)
		})
	}
}
