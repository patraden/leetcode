import heapq
from typing import List


class Solution:
    def mincostToHireWorkers(self, quality: List[int], wage: List[int], k: int) -> float:
        n, h = len(quality), []
        u = sorted([(wage[i] / quality[i], -quality[i]) for i in range(n)])

        umx = u[k - 1][0]
        qsum = 0

        for j in range(k):
            qsum -= u[j][1]
            heapq.heappush(h, u[j][1])

        res = qsum * umx
        for i in range(k, n):
            qmx = -heapq.heappop(h)
            q = -u[i][1]
            res = min(res, (qsum - qmx + q) * u[i][0])
            qsum += q - qmx
            heapq.heappush(h, -q)

        return res
