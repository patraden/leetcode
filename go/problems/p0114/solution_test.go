package p0114

import (
	"testing"

	"github.com/stretchr/testify/require"

	"leetcode/datastructures/binarytree"
)

func TestFlatten(t *testing.T) {
	t.Parallel()

	root := binarytree.Parse("[1,2,5,3,4,null,6]")
	flatten(root)

	for node := root; node != nil; node = node.Right {
		require.Nil(t, node.Left)
	}
}
