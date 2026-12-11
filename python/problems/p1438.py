from collections import deque
from typing import List


class Solution:
    def longestSubarray(self, nums: List[int], limit: int) -> int:

        l = 0
        res = 1
        minq, maxq = deque([0]), deque([0])

        for i in range(1, len(nums)):
            # set right pointer to i
            while minq and nums[minq[-1]] > nums[i]:
                minq.pop()
            minq.append(i)
            while maxq and nums[maxq[-1]] < nums[i]:
                maxq.pop()
            maxq.append(i)

            # shifting left pointer if needed
            while l < i and nums[maxq[0]] - nums[minq[0]] > limit:
                l += 1
                if minq[0] < l:
                    minq.popleft()
                if maxq[0] < l:
                    maxq.popleft()

            res = max(res, i - l + 1)
        return res
