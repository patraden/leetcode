from typing import List, Optional

from lc.binarytree import TreeNode


class Solution:
    def postorderTraversal(self, root: Optional[TreeNode]) -> List[int]:
        stack = []
        current = root
        res = []
        while True:
            while current:
                stack.append((current, False))
                current = current.left
            if stack:
                node, traversed = stack.pop()
                if traversed:
                    res.append(node.val)
                    continue
                stack.append((node, True))
                current = node.right
            else:
                break
        return res
