from typing import Optional

from lc.linkedlist import ListNode


class Solution:
    def reverseKGroup(self, head: Optional[ListNode], k: int) -> Optional[ListNode]:
        stack = []

        node = head
        m = 0
        while node and m < k:
            stack.append(node)
            node = node.next
            m += 1

        if len(stack) < k:
            return head

        root = prev = stack.pop()
        nxt = prev.next
        while stack:
            node = stack.pop()
            prev.next = node
            prev = node

        prev.next = self.reverseKGroup(nxt, k)
        return root
