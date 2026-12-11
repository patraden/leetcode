package p3021

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFlowerGame(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		n    int
		m    int
		want int64
	}{
		{name: "case 1", n: 3, m: 2, want: 3},
		{name: "case 2", n: 1, m: 1, want: 0},
		{name: "case 3", n: 4, m: 3, want: 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := flowerGame(tt.n, tt.m)
			require.Equal(t, tt.want, got)
		})
	}
}
