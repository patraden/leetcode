from typing import List


class Solution:
    def maxProfit(self, prices: List[int]) -> int:
        res = 0
        mn = prices[0]
        for i in range(1, len(prices)):
            if prices[i] > mn:
                res += prices[i] - mn
                mn = prices[i]
                continue

            mn = min(mn, prices[i])
        return res
