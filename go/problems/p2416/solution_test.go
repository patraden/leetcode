package p2416

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSumPrefixScores(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		words []string
		want  []int
	}{
		{
			name:  "test 1",
			words: []string{"abc", "ab", "bc", "b"},
			want:  []int{5, 4, 3, 2},
		},
		{
			name:  "test 2",
			words: []string{"abcd"},
			want:  []int{4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := sumPrefixScores(tt.words)
			require.Equal(t, tt.want, got)
		})
	}
}
