from typing import List, Optional

from lc.binarytree import TreeNode


class Solution:
    def rightSideView(self, root: Optional[TreeNode]) -> List[int]:
        def helper(level: list):
            nonlocal res

            if len(level) == 0:
                return

            res.append(level[-1].val)
            next_level = []
            for node in level:
                if node.left:
                    next_level.append(node.left)
                if node.right:
                    next_level.append(node.right)

            helper(next_level)

        res = []
        if not root:
            return res

        helper([root])

        return res
