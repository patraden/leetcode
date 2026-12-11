package p0011

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaxArea(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		height []int
		want   int
	}{
		{name: "test 1", height: []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, want: 49},
		{name: "test 2", height: []int{1, 1}, want: 1},
		{name: "test 3", height: []int{10, 3}, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := maxArea(tt.height)
			require.Equal(t, tt.want, got)
		})
	}
}
