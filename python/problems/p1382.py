from lc.binarytree import TreeNode


class Solution:
    def balanceBST(self, root: TreeNode) -> TreeNode:
        def inorder(node):
            nonlocal nums
            if node:
                inorder(node.left)
                nums.append(node.val)
                inorder(node.right)

        def balanced(a):
            if a:
                m = len(a) // 2
                node = TreeNode(a[m])
                node.left = balanced(a[:m])
                node.right = balanced(a[m + 1 :])
                return node

        nums = []
        inorder(root)
        return balanced(nums)
