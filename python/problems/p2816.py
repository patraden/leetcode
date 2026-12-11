from typing import Optional

from lc.linkedlist import ListNode


class Solution:
    def doubleIt(self, head: Optional[ListNode]) -> Optional[ListNode]:
        def helper(node):
            if node is None:
                return 0
            d = helper(node.next)
            res = (node.val * 2) // 10
            node.val = (node.val * 2) % 10 + d
            return res

        digit = helper(head)
        if digit == 0:
            return head
        root = ListNode(digit, head)
        return root
