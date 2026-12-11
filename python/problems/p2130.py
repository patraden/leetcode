from typing import Optional

from lc.linkedlist import ListNode


class Solution:
    def pairSum(self, head: Optional[ListNode]) -> int:
        node = head
        a = []
        while node:
            a.append(node.val)
            node = node.next
        assert len(a) % 2 == 0

        s = -float("inf")
        for i in range(len(a) // 2 + 1):
            s = max(s, a[i] + a[len(a) - 1 - i])
        return s
