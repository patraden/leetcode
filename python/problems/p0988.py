from typing import Optional

from lc.binarytree import TreeNode


class Solution:
    def smallestFromLeaf(self, root: Optional[TreeNode]) -> str:
        stack = [(root, [root.val])]
        mn_prefix = None
        while stack:
            node, prefix = stack.pop()
            if node.left is None and node.right is None:
                mn_prefix = prefix[::-1] if mn_prefix is None else min(prefix[::-1], mn_prefix)
            if node.left is not None:
                stack.append((node.left, prefix + [node.left.val]))
            if node.right is not None:
                stack.append((node.right, prefix + [node.right.val]))
        return "".join(chr(97 + num) for num in mn_prefix)
