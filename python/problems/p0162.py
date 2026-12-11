from typing import List


class Solution:
    def findPeakElement(self, nums: List[int]) -> int:
        lo, hi = 0, len(nums)
        nums += [float("-inf")]
        while lo < hi:
            mi = (lo + hi) // 2
            if nums[mi] > nums[mi + 1]:
                hi = mi
            else:
                lo = mi + 1
        return lo
