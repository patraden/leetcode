package p0530

import (
	"testing"

	"github.com/stretchr/testify/require"

	"leetcode/datastructures/binarytree"
)

func TestGetMinimumDifference(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		root *TreeNode
		want int
	}{
		{name: "test 1", root: binarytree.Parse("[4,2,6,1,3]"), want: 1},
		{name: "test 2", root: binarytree.Parse("[1,0,48,null,null,12,49]"), want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := getMinimumDifference(tt.root)
			require.Equal(t, tt.want, got)
		})
	}
}
