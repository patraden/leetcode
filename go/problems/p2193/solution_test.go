package p2193

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMinMovesToMakePalindrome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		want int
	}{
		{name: "test 1", s: "aabb", want: 2},
		{name: "test 2", s: "letelt", want: 2},
		{name: "test 3", s: "aletelt", want: 5},
		{name: "test 4", s: "skwhhaaunskegmdtutlgtteunmuuludii", want: 163},
		{name: "test 5", s: "s", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := minMovesToMakePalindrome(tt.s)
			require.Equal(t, tt.want, got)
		})
	}
}
