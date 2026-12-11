package p0230

import (
	"testing"

	"github.com/stretchr/testify/require"

	"leetcode/datastructures/binarytree"
)

func TestKthSmallest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		root string
		k    int
		want int
	}{
		{name: "test 1", root: "[3,1,4,null,2]", k: 1, want: 1},
		{name: "test 2", root: "[5,3,6,2,4,null,null,1]", k: 3, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := kthSmallest(binarytree.Parse(tt.root), tt.k)
			require.Equal(t, tt.want, got)
		})
	}
}
