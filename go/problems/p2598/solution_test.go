package p2598

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFindSmallestInteger(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		nums  []int
		value int
		want  int
	}{
		{name: "test 1", nums: []int{1, -10, 7, 13, 6, 8}, value: 5, want: 4},
		{name: "test 2", nums: []int{1, -10, 7, 13, 6, 8}, value: 7, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := findSmallestInteger(tt.nums, tt.value)
			require.Equal(t, tt.want, got)
		})
	}
}
