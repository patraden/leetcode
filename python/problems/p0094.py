from typing import List, Optional

from lc.binarytree import TreeNode


class Solution:
    def inorderTraversal(self, root: Optional[TreeNode]) -> List[int]:
        stack = []
        current = root
        res = []
        while True:
            while current:
                stack.append(current)
                current = current.left
            if stack:
                current = stack.pop()
                res.append(current.val)
                current = current.right
            else:
                break
        return res
