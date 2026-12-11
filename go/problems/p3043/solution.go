package p3043

import (
	"strconv"
)

func longestCommonPrefix(arr1 []int, arr2 []int) int {

	root := NewTrieNode()
	for _, num := range arr1 {
		strNum := strconv.Itoa(num)
		root.Add(strNum)
	}

	res := 0
	for _, num := range arr2 {
		node := root
		for i, r := range strconv.Itoa(num) {
			if v, ok := node.Alphabet[r]; ok {
				node = v
				res = max(res, i+1)
			} else {
				break
			}
		}
	}

	return res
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
