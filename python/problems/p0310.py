from collections import defaultdict
from queue import SimpleQueue
from typing import List


class Solution:
    def findMinHeightTrees(self, n: int, edges: List[List[int]]) -> List[int]:
        if n == 1:
            return [0]

        nodes = defaultdict(list)
        degrees = [0] * n
        for u, w in edges:
            nodes[u].append(w)
            nodes[w].append(u)
            degrees[u] += 1
            degrees[w] += 1

        q = SimpleQueue()
        for w in nodes:
            if degrees[w] == 1:
                q.put(w)

        remain = n
        while remain > 2:
            size = q.qsize()
            remain -= size
            for _ in range(size):
                leaf = q.get()
                for w in nodes[leaf]:
                    degrees[w] -= 1
                    if degrees[w] == 1:
                        q.put(w)
        res = []
        while not q.empty():
            e = q.get()
            res.append(e)

        return res
