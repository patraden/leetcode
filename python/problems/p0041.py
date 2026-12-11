from typing import List


class Solution:
    def firstMissingPositive(self, nums: List[int]) -> int:
        _min_positive = None
        nums.append(-1)
        n = len(nums)
        for i in range(n):
            if 0 < nums[i] < n:
                if not _min_positive or nums[i] < _min_positive:
                    _min_positive = nums[i]
            else:
                nums[i] = None

        #  _min_positive is None == "all negative"
        #  _min_positive > 1 == "1 is free"
        if _min_positive is None or _min_positive != 1:
            return 1

        for i in range(n):
            if nums[i] is not None:
                k = nums[i]
                while (k and k != i) and (nums[k] is None or nums[k] != k):
                    nums[i], nums[k] = nums[k], nums[i]
                    k = nums[i]
                if nums[i] and nums[i] != i:
                    nums[i] = None
        for i in range(1, n):
            if not nums[i]:
                return i
        return n
