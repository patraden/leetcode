from typing import Optional

from lc.binarytree import TreeNode


class BSTIterator:
    def __init__(self, root: Optional[TreeNode]):
        self.root = root
        self.stack = []
        current = self.root
        while current:
            self.stack.append(current)
            current = current.left

    def next(self) -> int:
        if self.stack:
            node = self.stack.pop()
            val = node.val
            current = node.right
            while current:
                self.stack.append(current)
                current = current.left
            return val

    def hasNext(self) -> bool:
        return len(self.stack) > 0
