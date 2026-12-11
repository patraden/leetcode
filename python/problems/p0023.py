from typing import List, Optional

from lc.linkedlist import ListNode


class Solution:
    def mergeKLists(self, lists: List[Optional[ListNode]]) -> Optional[ListNode]:
        from queue import PriorityQueue

        n = len(lists)
        q = PriorityQueue(n)
        for i in range(n):
            if lists[i]:
                q.put((lists[i].val, i))
                lists[i] = lists[i].next

        if q.qsize() > 0:
            node = None
            first = None
            while q.qsize() > 0:
                val, k = q.get()
                if node is not None:
                    node.next = ListNode(val)
                    node = node.next
                else:
                    node = ListNode(val)
                    first = node
                if lists[k]:
                    q.put((lists[k].val, k))
                    lists[k] = lists[k].next
            return first
