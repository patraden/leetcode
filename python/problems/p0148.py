from typing import Optional

from lc.linkedlist import ListNode


class Solution:
    def sortHelper(self, start, size):
        if size == 1:
            return start

        mid = start
        count = 1
        while count < size // 2:
            mid = mid.next
            count += 1

        start_left = start
        start_right = mid.next
        mid.next = None  # disconnecting left and right lists

        left = self.sortHelper(start_left, count)
        right = self.sortHelper(start_right, size - count)

        root = prev = None

        while left or right:
            if left and right:
                if left.val <= right.val:
                    node = left
                    left = left.next
                else:
                    node = right
                    right = right.next
            elif left:
                node = left
                left = left.next
            else:
                node = right
                right = right.next

            if not prev:
                root = node
            else:
                prev.next = node
            prev = node

        return root

    def sortList(self, head: Optional[ListNode]) -> Optional[ListNode]:
        if head is None:
            return head

        size = 0
        node = head
        while node:
            size += 1
            node = node.next

        return self.sortHelper(head, size)
