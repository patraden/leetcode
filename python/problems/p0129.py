from typing import Optional

from lc.binarytree import TreeNode


class Solution:
    def sumNumbers(self, root: Optional[TreeNode]) -> int:
        stack = [(root, "")]
        res = 0
        while stack:
            n, prefix = stack.pop()
            prefix += str(n.val)
            if n.left is None and n.right is None:
                res += int(prefix)
            if n.left:
                stack.append((n.left, prefix))
            if n.right:
                stack.append((n.right, prefix))

        return res
