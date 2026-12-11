package trie

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTrieAdd(t *testing.T) {
	t.Parallel()

	root := NewTrieNode()
	root.Add("car")
	root.Add("cart")
	root.Add("cat")

	walk := func(word string) *TrieNode {
		node := root
		for _, r := range word {
			node = node.Alphabet[r]
			if node == nil {
				return nil
			}
		}
		return node
	}

	require.True(t, walk("car").IsTerminal)
	require.True(t, walk("cart").IsTerminal)
	require.True(t, walk("cat").IsTerminal)
	require.False(t, walk("ca").IsTerminal)
	require.Len(t, walk("ca").Alphabet, 2)
	require.Nil(t, walk("dog"))
}
