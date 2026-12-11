package p0214

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShortestPalindrome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		want string
	}{
		{name: "test 1", s: "aacecaaa", want: "aaacecaaa"},
		{name: "test 2", s: "abcd", want: "dcbabcd"},
		{name: "test 3", s: "abba", want: "abba"},
		{name: "test 4", s: "x", want: "x"},
		{name: "test 5", s: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := shortestPalindrome(tt.s)
			require.Equal(t, tt.want, got)
		})
	}
}
