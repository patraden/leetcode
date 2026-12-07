package problems

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateTreesHelper(t *testing.T) {
	t.Parallel()

	res := generateTrees(1)
	require.Equal(t, 1, len(res))
	w := res[0]
	require.Equal(t, 1, w.Val)

	res = generateTrees(3)
	for _, w := range res {
		fmt.Println(w.Val)
		fmt.Println(w.Left)
		fmt.Println(w.Right)
	}
}
