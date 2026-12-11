package p0530

import (
	"math"
)

func inorder(node *TreeNode, prev *int, res *int) {
	if node == nil {
		return
	}
	inorder(node.Left, prev, res)
	if *prev != math.MaxInt {
		*res = min(*res, abs(node.Val-*prev))
	}
	*prev = node.Val
	inorder(node.Right, prev, res)

}

func getMinimumDifference(root *TreeNode) int {
	res, prev := math.MaxInt, math.MaxInt
	inorder(root, &prev, &res)
	return res
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
