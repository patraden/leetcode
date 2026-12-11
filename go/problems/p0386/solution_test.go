package p0386

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLexicalOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		n    int
		want []int
	}{
		{name: "test 1", n: 13, want: []int{1, 10, 11, 12, 13, 2, 3, 4, 5, 6, 7, 8, 9}},
		{name: "test 2", n: 2, want: []int{1, 2}},
		{name: "test 3", n: 1, want: []int{1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := lexicalOrder(tt.n)
			require.Equal(t, tt.want, got)
		})
	}
}
