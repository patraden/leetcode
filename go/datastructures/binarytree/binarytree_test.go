package binarytree

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		root string
		want []int
	}{
		{name: "empty", root: "[]", want: nil},
		{name: "right then left", root: "[1,null,2,3]", want: []int{1, 3, 2}},
		{name: "bst", root: "[4,2,7,1,3,6,9]", want: []int{1, 2, 3, 4, 6, 7, 9}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := InOrder(Parse(tt.root))
			require.Equal(t, tt.want, got)
		})
	}
}
