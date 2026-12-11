from typing import List, Optional

from lc.binarytree import TreeNode


class Solution:
    def sortedArrayToBST(self, nums: List[int]) -> Optional[TreeNode]:
        def helper(a):
            if len(a) == 0:
                return None

            if len(a) == 1:
                return TreeNode(a[0])

            m = len(a) // 2
            root = TreeNode(a[m])
            root.left = helper(a[:m])
            root.right = helper(a[m + 1 :])
            return root

        return helper(nums)
