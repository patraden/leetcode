from typing import Optional

from lc.linkedlist import ListNode


class Solution:
    def removeNodes(self, head: Optional[ListNode]) -> Optional[ListNode]:
        stack = []
        node = head
        while node:
            while stack and stack[-1].val < node.val:
                stack.pop()
            stack.append(node)
            node = node.next

        root = None
        for i in range(len(stack)):
            node = stack[i]
            if not root:
                root = node
            node.next = stack[i + 1] if i + 1 < len(stack) else None

        return root
