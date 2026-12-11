from typing import List


class Solution:
    def minSubArrayLen(self, target: int, nums: List[int]) -> int:
        if len(nums) < 1:
            return 0

        res = len(nums) + 1
        left = right = 0

        s = nums[0]
        while left <= right < len(nums):
            if s < target:
                right += 1
                if right < len(nums):
                    s += nums[right]
            else:
                res = min(res, right - left + 1)
                s -= nums[left]
                left += 1

        if res == len(nums) + 1:
            return 0

        return res
