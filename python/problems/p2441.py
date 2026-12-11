from typing import List


class Solution:
    def findMaxK(self, nums: List[int]) -> int:
        d = set()
        res = None
        for num in nums:
            if num in d:
                res = abs(num) if res is None else max(res, abs(num))
            d.add(-num)
        return res if res else -1
