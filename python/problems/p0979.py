from typing import Optional

from lc.binarytree import TreeNode


class Solution:
    def distributeCoins(self, root: Optional[TreeNode]) -> int:
        def helper(node):
            if node is None:
                return 0, 0

            l_debt, l_count = helper(node.left)
            r_debt, r_count = helper(node.right)
            debt = node.val - 1 + l_debt + r_debt
            count = l_count + r_count + abs(debt)
            return debt, count

        debt, count = helper(root)
        assert debt == 0
        return count
