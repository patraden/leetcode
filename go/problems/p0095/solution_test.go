package p0095

import (
	"testing"

	"github.com/stretchr/testify/require"

	"leetcode/datastructures/binarytree"
)

func TestGenerateTrees(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		n    int
		want []string
	}{
		{name: "case 1", n: 1, want: []string{"[1]"}},
		{name: "case 2", n: 3, want: []string{"[1,null,2,null,3]", "[1,null,3,2]", "[2,1,3]", "[3,1,null,null,2]", "[3,2,null,1]"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, root := range generateTrees(tt.n) {
				got = append(got, binarytree.Format(root))
			}
			require.ElementsMatch(t, tt.want, got)
		})
	}
}
