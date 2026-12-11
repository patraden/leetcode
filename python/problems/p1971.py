from queue import SimpleQueue
from typing import List


class Solution:
    def validPath(self, n: int, edges: List[List[int]], source: int, destination: int) -> bool:
        if source == destination:
            return True

        nodes = [[] for _ in range(n)]
        for u, v in edges:
            nodes[u].append(v)
            nodes[v].append(u)

        q = SimpleQueue()
        q.put(source)
        visited = {source}

        while not q.empty():
            u = q.get()
            for w in nodes[u]:
                if w not in visited:
                    if w == destination:
                        return True
                    q.put(w)
                    visited.add(w)
        return False
