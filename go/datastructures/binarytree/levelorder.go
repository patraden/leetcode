package binarytree

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse builds a tree from LeetCode level-order notation, e.g. "[1,null,2,3]".
func Parse(s string) *TreeNode {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
	if strings.TrimSpace(s) == "" {
		return nil
	}

	vals := strings.Split(s, ",")
	nodes := make([]*TreeNode, len(vals))
	for i, v := range vals {
		v = strings.TrimSpace(v)
		if v == "null" {
			continue
		}

		n, err := strconv.Atoi(v)
		if err != nil {
			panic(fmt.Sprintf("binarytree.Parse: bad value %q in %q", v, s))
		}
		nodes[i] = &TreeNode{Val: n}
	}

	if nodes[0] == nil {
		return nil
	}

	queue := []*TreeNode{nodes[0]}
	i := 1
	for len(queue) > 0 && i < len(nodes) {
		cur := queue[0]
		queue = queue[1:]

		cur.Left = nodes[i]
		i++
		if cur.Left != nil {
			queue = append(queue, cur.Left)
		}

		if i < len(nodes) {
			cur.Right = nodes[i]
			i++
			if cur.Right != nil {
				queue = append(queue, cur.Right)
			}
		}
	}

	return nodes[0]
}

// Format returns the tree in LeetCode level-order notation, e.g. "[1,null,2,3]".
func Format(root *TreeNode) string {
	var out []string
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if n == nil {
			out = append(out, "null")
			continue
		}

		out = append(out, strconv.Itoa(n.Val))
		queue = append(queue, n.Left, n.Right)
	}

	for len(out) > 0 && out[len(out)-1] == "null" {
		out = out[:len(out)-1]
	}

	return "[" + strings.Join(out, ",") + "]"
}
