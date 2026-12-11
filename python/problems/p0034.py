from bisect import bisect_left, bisect_right
from typing import List


class Solution:
    def searchRange(self, nums: List[int], target: int) -> List[int]:
        lo = bisect_left(a=nums, x=target)
        hi = bisect_right(a=nums, x=target)
        if lo < len(nums) and nums[lo] == target:
            return [lo, hi - 1]
        return [-1, -1]

    def left_most(self, nums: List[int], target: int) -> List[int]:
        lo, hi = 0, len(nums)

        while lo < hi:
            m = (lo + hi) // 2
            if nums[m] < target:
                lo = m + 1
            else:
                hi = m
        return lo

    def right_most(self, nums: List[int], target: int) -> List[int]:
        lo, hi = 0, len(nums)

        while lo < hi:
            m = (lo + hi) // 2
            if target < nums[m]:
                hi = m
            else:
                lo = m + 1
        return lo
