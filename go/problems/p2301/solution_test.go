package p2301

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMatchReplacement(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		s        string
		sub      string
		mappings [][]byte
		want     bool
	}{
		{name: "test 1", s: "fool3e7bar", sub: "leet", mappings: [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}}, want: true},
		{name: "test 2", s: "fooleetbar", sub: "f00l", mappings: [][]byte{{'o', '0'}}, want: false},
		{name: "test 3", s: "Fool33tbaR", sub: "leetd", mappings: [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}, {'d', 'b'}, {'p', 'b'}}, want: true},
		{name: "test 4", s: "Fool", sub: "Fo4l", mappings: [][]byte{{'4', 'o'}}, want: true},
		{name: "test 5", s: "Fool", sub: "Fo4le", mappings: [][]byte{{'4', 'o'}}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := matchReplacement(tt.s, tt.sub, tt.mappings)
			require.Equal(t, tt.want, got)
		})
	}
}
