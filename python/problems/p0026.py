from typing import List


class Solution:
    def removeDuplicates(self, nums: List[int]) -> int:
        n = len(nums)
        j = 0
        last = nums[j]
        for i in range(1, n):
            if nums[i] > last:
                last = nums[i]
                j += 1
                nums[j] = last
            if i == n - 1:
                for k in range(j + 1, n):
                    nums[k] = None
        return j + 1
