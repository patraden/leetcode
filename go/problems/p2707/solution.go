package p2707

import (
	"math"
)

func minExtraChar(s string, dictionary []string) int {

	root := NewTrieNode()
	for _, word := range dictionary {
		root.Add(word)
	}

	dp := make([]int, len(s)+1)
	for i := 0; i < len(dp); i++ {
		dp[i] = math.MaxInt
	}
	dp[0] = 0

	for i := 1; i < len(dp); i++ {
		node := root
		for j := i; j-1 < len(s); j++ {
			r := rune(s[j-1])
			v, ok := node.Alphabet[r]
			if !ok {
				break
			}
			node = v
			if node.IsTerminal {
				dp[j] = min(dp[i-1], dp[j])
			}
		}
		dp[i] = min(dp[i], dp[i-1]+1)
	}

	return dp[len(dp)-1]

}

type TrieNode struct {
	Alphabet   map[rune]*TrieNode
	IsTerminal bool
}

func NewTrieNode() *TrieNode {
	return &TrieNode{
		Alphabet:   map[rune]*TrieNode{},
		IsTerminal: false,
	}
}

func (t *TrieNode) Add(word string) {
	node := t
	for _, r := range word {
		if v, ok := node.Alphabet[r]; ok {
			node = v
		} else {
			node.Alphabet[r] = NewTrieNode()
			node = node.Alphabet[r]
		}
	}
	node.IsTerminal = true
}
