package p2785

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSortVowels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    string
		want string
	}{
		{name: "test 1", s: "lEetcOde", want: "lEOtcede"},
		{name: "test 2", s: "lYmpH", want: "lYmpH"},
		{name: "test 3", s: "lEedadasadsAAAtUUUcOde", want: "lAAdAdEsOdsUUUtaaacede"},
		{name: "test 4", s: "U", want: "U"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := sortVowels(tt.s)
			require.Equal(t, tt.want, got)
		})
	}
}
