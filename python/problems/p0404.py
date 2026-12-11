from typing import Optional

from lc.binarytree import TreeNode


class Solution:
    def sumOfLeftLeaves(self, root: Optional[TreeNode]) -> int:
        res = 0
        from_right = True
        current = root
        stack = []
        while True:
            if current is not None:
                stack.append(current)
                if current.left is None and current.right is None and not from_right:
                    res += current.val
                current = current.left
                from_right = False
                continue
            elif stack:
                current = stack.pop()
                current = current.right
                from_right = True
            else:
                break
        return res
