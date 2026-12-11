from typing import Optional

from lc.linkedlist import ListNode


class Solution:
    def rotateRight(self, head: Optional[ListNode], k: int) -> Optional[ListNode]:

        if head is None:
            return head

        node = head
        size = 1
        while node.next:
            node = node.next
            size += 1
        last = node

        k %= size

        if k == 0 or size == 1:
            return head

        i = 1
        node = head
        while i < size - k:
            node = node.next
            i += 1

        root = node.next
        node.next = None
        last.next = head

        return root
