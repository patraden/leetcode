from typing import List


class Solution:
    def checkSubarraySum(self, nums: List[int], k: int) -> bool:
        p = 0
        h = {p: -1}
        for i in range(len(nums)):
            num = nums[i]
            p += num
            p %= k
            if p in h and (i - h[p]) >= 2:
                return True
            h.setdefault(p, i)
        return False
