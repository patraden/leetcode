package problems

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
		{
			"test 1",
			"fool3e7bar",
			"leet",
			[][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}},
			true,
		},
		{
			"test 2",
			"fooleetbar",
			"f00l",
			[][]byte{{'o', '0'}},
			false,
		},
		{
			"test 3",
			"Fool33tbaR",
			"leetd",
			[][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}, {'d', 'b'}, {'p', 'b'}},
			true,
		},
		{
			"test 4",
			"Fool",
			"Fo4l",
			[][]byte{{'4', 'o'}},
			true,
		},
		{
			"test 5",
			"Fool",
			"Fo4le",
			[][]byte{{'4', 'o'}},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := matchReplacement(tt.s, tt.sub, tt.mappings)
			require.Equal(t, tt.want, got)
		})
	}
}
