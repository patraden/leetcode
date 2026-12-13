package p3983

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCanMakeSubsequence(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		t    string
		want bool
	}{
		{name: "example 1", s: "cat", t: "chat", want: true},
		{name: "example 2", s: "plane", t: "apple", want: false},
		{name: "example 3", s: "az", t: "bzy", want: true},
		{name: "example 4", s: "go", t: "o", want: false},
		{name: "example 5", s: "yz", t: "zbaa", want: false},
		{name: "example 6", s: "zya", t: "yzbbyz", want: true},
		{name: "example 7", s: "x", t: "y", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := canMakeSubsequence(tt.s, tt.t)
			require.Equal(t, tt.want, got)
		})
	}
}
