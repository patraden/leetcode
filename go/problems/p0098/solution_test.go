package p0098

import (
	"testing"

	"github.com/stretchr/testify/require"

	"leetcode/datastructures/binarytree"
)

func TestIsValidBST(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		root string
		want bool
	}{
		{name: "test 0", root: "[2]", want: true},
		{name: "test 1", root: "[2,1,3]", want: true},
		{name: "test 2", root: "[5,1,4,null,null,3,6]", want: false},
		{name: "test 3", root: "[5,4,6,null,null,3,7]", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := isValidBST(binarytree.Parse(tt.root))
			require.Equal(t, tt.want, got)
		})
	}
}
