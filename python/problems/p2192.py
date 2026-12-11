from typing import List


class Solution:
    def getAncestors(self, n: int, edges: List[List[int]]) -> List[List[int]]:
        nodes = [[] for _ in range(n)]
        parents = [[] for _ in range(n)]
        res = [[] for _ in range(n)]

        for w, u in edges:
            nodes[u].append(w)
            parents[w].append(u)

        white, grey, black = 0, 1, 2
        colors = [white] * n

        for i in range(n):
            stack = [i]
            while stack:
                u = stack.pop()
                if colors[u] == white:
                    colors[u] = grey
                    stack.append(u)
                    for w in nodes[u]:
                        if colors[w] == white:
                            stack.append(w)
                elif colors[u] == grey:
                    for p in parents[u]:
                        res[p] += res[u]
                        res[p].append(u)
                        res[p] = sorted(set(res[p]))
                    colors[u] = black
        return res
