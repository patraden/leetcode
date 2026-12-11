from typing import List


class Solution:
    def maxSatisfied(self, customers: List[int], grumpy: List[int], minutes: int) -> int:
        n = len(grumpy)
        prefix = [0]
        p = res = 0
        for i in range(n):
            if grumpy[i] == 1:
                p += customers[i]
            else:
                res += customers[i]
            prefix.append(p)

        mx = 0
        for i in range(minutes, n + 1):
            mx = max(mx, prefix[i] - prefix[i - minutes])

        return mx + res
