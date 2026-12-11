package p1684

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCountConsistentStrings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		allowed string
		words   []string
		want    int
	}{
		{
			name:    "test 1",
			allowed: "ab",
			words:   []string{"ad", "bd", "aaab", "baa", "badab"},
			want:    2,
		},
		{
			name:    "test 2",
			allowed: "abc",
			words:   []string{"a", "b", "c", "ab", "ac", "bc", "abc"},
			want:    7,
		},
		{
			name:    "test 3",
			allowed: "cad",
			words:   []string{"cc", "acd", "b", "ba", "bac", "bad", "ac", "d"},
			want:    4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := countConsistentStrings(tt.allowed, tt.words)
			require.Equal(t, tt.want, got)
		})
	}
}
