from typing import Optional


# Definition for a Node.
class Node:
    def __init__(self, val=0, neighbors=None):
        self.val = val
        self.neighbors = neighbors if neighbors is not None else []


class Solution:
    def cloneGraph(self, node: Optional["Node"]) -> Optional["Node"]:
        from queue import SimpleQueue

        if node is None:
            return None

        q = SimpleQueue()
        q.put(node)

        clones = {}
        visited = {node}

        while q.qsize() > 0:
            v = q.get()
            v_clone = clones.setdefault(v, Node(v.val))
            for w in v.neighbors:
                w_clone = clones.setdefault(w, Node(w.val))
                v_clone.neighbors.append(w_clone)
                if w not in visited:
                    visited.add(w)
                    q.put(w)

        return clones[node]
