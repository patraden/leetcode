from typing import Optional

from lc.binarytree import TreeNode


class Solution:
    def maxPathSum(self, root: Optional[TreeNode]) -> int:
        def solution_helper(node):
            val = node.val

            if node.left is None and node.right is None:
                return node.val, node.val
            elif node.left is None and node.right is not None:
                max_inside_right, max_up_to_rt_right = solution_helper(node.right)
                max_up_to_rt = max(val, val + max_up_to_rt_right)
                max_inside = max(max_up_to_rt, max_inside_right)
                return max_inside, max_up_to_rt
            elif node.left is not None and node.right is None:
                max_inside_left, max_up_to_rt_left = solution_helper(node.left)
                max_up_to_rt = max(val, val + max_up_to_rt_left)
                max_inside = max(max_up_to_rt, max_inside_left)
                return max_inside, max_up_to_rt

            max_inside_left, max_up_to_rt_left = solution_helper(node.left)
            max_inside_right, max_up_to_rt_right = solution_helper(node.right)
            max_up_to_rt = max(val, val + max(max_up_to_rt_left, max_up_to_rt_right))
            max_inside = max(
                max_up_to_rt, val + max_up_to_rt_left + max_up_to_rt_right, max_inside_left, max_inside_right
            )
            return max_inside, max_up_to_rt

        return max(solution_helper(root))
