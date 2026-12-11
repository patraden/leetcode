from bisect import bisect_left
from itertools import accumulate
from typing import List


class Solution:
    def findMaximumLength(self, nums: List[int]) -> int:
        n = len(nums)
        dp = [0] * (n + 1)  # length of the result
        idx = [0] * (n + 1)
        acc = list(accumulate(nums, initial=0))

        j = 0
        for i in range(1, n + 1):
            j = max(j, idx[i])
            dp[i] = dp[j] + 1
            k = bisect_left(acc, 2 * acc[i] - acc[j])
            if k < len(idx):
                idx[k] = i
        return dp[n]

        # for i in range(1, n + 1):
        #     if dp[i] == 0:
        #         dp[i] = dp[i - 1]
        #         vl[i] = vl[i - 1] + nums[i - 1]
        #
        #     target = vl[i] + prefixes[i]
        #     idx = bisect_left(prefixes, target)
        #     if idx < len(prefixes):
        #         dp[idx] = dp[i] + 1
        #         vl[idx] = prefixes[idx] - prefixes[i]
        #
        # return dp[n]
