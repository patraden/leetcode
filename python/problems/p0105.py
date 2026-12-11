from typing import List, Optional

from lc.binarytree import TreeNode


class Solution:
    def buildTree(self, preorder: List[int], inorder: List[int]) -> Optional[TreeNode]:
        inorder_hash = dict(zip(inorder, range(len(inorder))))

        def helper(idx, start, end) -> Optional[TreeNode]:
            nonlocal preorder, inorder_hash

            if not (0 <= idx < len(preorder)):
                return None

            m = inorder_hash[preorder[idx]]
            if start >= end or not (start <= m < end):
                return None

            root = TreeNode(preorder[idx])
            root.left = helper(idx + 1, start, m)
            root.right = helper(idx + m + 1 - start, m + 1, end)

            return root

        return helper(0, 0, len(preorder))
