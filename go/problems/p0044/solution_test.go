package p0044

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsMatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		p    string
		want bool
	}{
		{name: "TestCase1", s: "aa", p: "a", want: false},
		{name: "TestCase2", s: "aa", p: "*", want: true},
		{name: "TestCase3", s: "cb", p: "?a", want: false},
		{name: "TestCase4", s: "cba", p: "??a", want: true},
		{name: "TestCase5", s: "cbdajdhasa", p: "*jdhas*?", want: true},
		{name: "TestCase6", s: "", p: "", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := isMatch(tt.s, tt.p)
			require.Equal(t, tt.want, got)
		})
	}
}
