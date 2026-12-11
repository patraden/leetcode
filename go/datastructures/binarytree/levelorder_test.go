package binarytree

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseFormatRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
	}{
		{name: "empty", in: "[]"},
		{name: "single", in: "[1]"},
		{name: "full", in: "[4,2,7,1,3,6,9]"},
		{name: "right chain", in: "[1,null,2,null,3]"},
		{name: "gaps", in: "[5,4,8,11,null,13,4,7,2,null,null,null,1]"},
		{name: "negative", in: "[-10,9,20,null,null,15,7]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := Format(Parse(tt.in))
			require.Equal(t, tt.in, got)
		})
	}
}

func TestParseShape(t *testing.T) {
	t.Parallel()

	root := Parse("[1, null, 2, 3]")

	require.Equal(t, 1, root.Val)
	require.Nil(t, root.Left)
	require.Equal(t, 2, root.Right.Val)
	require.Equal(t, 3, root.Right.Left.Val)
	require.Nil(t, root.Right.Right)
}

func TestFormatTrimsTrailingNulls(t *testing.T) {
	t.Parallel()

	root := &TreeNode{Val: 1, Left: &TreeNode{Val: 2}}

	require.Equal(t, "[1,2]", Format(root))
	require.Equal(t, "[]", Format(nil))
}
