from typing import List, Optional

from lc.linkedlist import ListNode


class Solution:
    def nodesBetweenCriticalPoints(self, head: Optional[ListNode]) -> List[int]:
        prev = pprev = None
        node = head

        i = 0
        f = p = -1

        mn = float("inf")
        mx = float("-inf")

        while node:
            if prev and pprev:
                if (prev.val > node.val and prev.val > pprev.val) or (prev.val < node.val and prev.val < pprev.val):
                    if p != -1:
                        mn = min(mn, i - p)
                    if f != -1:
                        mx = max(mx, i - f)

                    p = i
                    if f == -1:
                        f = p

            pprev = prev
            prev = node
            node = node.next
            i += 1

        return [mn if mn != float("inf") else -1, mx if mx != float("-inf") else -1]
