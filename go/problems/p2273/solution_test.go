package p2273

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRemoveAnagrams(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		words []string
		want  []string
	}{
		{
			name:  "test 1",
			words: []string{"abba", "baba", "bbaa", "cd", "cd"},
			want:  []string{"abba", "cd"},
		},
		{
			name:  "test 2",
			words: []string{"a", "b", "c", "d", "e"},
			want:  []string{"a", "b", "c", "d", "e"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := removeAnagrams(tt.words)
			require.Equal(t, tt.want, got)
		})
	}
}
