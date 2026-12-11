from typing import Optional

from lc.linkedlist import ListNode


class Solution:
    def mergeNodes(self, head: Optional[ListNode]) -> Optional[ListNode]:

        node = head
        prev = root = None
        prefix = 0

        while node:
            prefix += node.val
            if node.val == 0 and prefix > 0:
                n = ListNode(prefix)
                prefix = 0
                if not prev:
                    prev = n
                    root = n
                else:
                    prev.next = n
                    prev = n
            node = node.next
        return root
