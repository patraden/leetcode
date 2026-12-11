package binarytree

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

type NodeR struct {
	Val   int
	Left  *NodeR
	Right *NodeR
	Next  *NodeR
}

func InOrder(root *TreeNode) []int {
	var out []int
	var walk func(*TreeNode)
	walk = func(n *TreeNode) {
		if n == nil {
			return
		}
		walk(n.Left)
		out = append(out, n.Val)
		walk(n.Right)
	}
	walk(root)

	return out
}

func InOrderTraversal(root *NodeR, fn func(*NodeR)) {
	if root == nil {
		return
	}

	InOrderTraversal(root.Left, fn)
	fn(root)
	InOrderTraversal(root.Right, fn)
}
