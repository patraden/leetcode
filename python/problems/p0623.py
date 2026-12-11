from typing import Optional

from lc.binarytree import TreeNode


class Solution:
    def addOneRow(self, root: Optional[TreeNode], val: int, depth: int) -> Optional[TreeNode]:
        if depth == 1:
            return TreeNode(val, left=root)

        layer = [root]
        i = 1
        while layer and i < depth:
            if i == depth - 1:
                for node in layer:
                    l, r = node.left, node.right
                    node.left = TreeNode(val, left=l)
                    node.right = TreeNode(val, right=r)
                return root

            new_layer = []
            for node in layer:
                if node.left:
                    new_layer.append(node.left)
                if node.right:
                    new_layer.append(node.right)
            layer = new_layer
            i += 1
