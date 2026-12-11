from bisect import bisect_left
from typing import List


class Solution:
    def lengthOfLIS(self, nums: List[int]) -> int:
        sub = [nums[0]]  # curr longest increasing subsequence
        for i in range(1, len(nums)):
            if nums[i] > sub[-1]:
                sub.append(nums[i])
            else:
                j = bisect_left(sub, nums[i])
                sub[j] = nums[i]
        return len(sub)
