from typing import Optional

from lc.binarytree import TreeNode


class Solution:
    def removeLeafNodes(self, root: Optional[TreeNode], target: int) -> Optional[TreeNode]:
        def helper(node, parent=None, direction=None):
            if node is None:
                return

            helper(node.left, node, 0)
            helper(node.right, node, 1)

            if node.val == target and node.left is None and node.right is None:
                if parent is not None:
                    if direction == 0:
                        parent.left = None
                    elif direction == 1:
                        parent.right = None
                else:
                    return None
            return node

        return helper(root)
