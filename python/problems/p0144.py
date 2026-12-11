from typing import List, Optional

from lc.binarytree import TreeNode


class Solution:
    def preorderTraversal(self, root: Optional[TreeNode]) -> List[int]:
        stack = []
        current = root
        res = []
        while True:
            while current:
                res.append(current.val)
                stack.append(current)
                current = current.left
            if stack:
                current = stack.pop()
                current = current.right
            else:
                break
        return res
