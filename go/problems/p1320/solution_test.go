package p1320

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMinimumDistance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		word string
		want int
	}{
		{name: "Test1", word: "CAKE", want: 3},
		{name: "Test2", word: "HAPPY", want: 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := minimumDistance(tt.word)
			require.Equal(t, tt.want, got)
		})
	}
}
