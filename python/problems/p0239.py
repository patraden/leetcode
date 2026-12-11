#  https://leetcode.com/problems/sliding-window-maximum/

from collections import deque
from typing import List


class Solution:
    def maxSlidingWindow(self, nums: List[int], k: int) -> List[int]:
        n = len(nums)

        q = deque()
        res = []
        for i in range(n):
            if i > k - 1:
                res.append(nums[q[0]])
                while q and q[0] <= i - k:
                    q.popleft()
            while q and nums[i] >= nums[q[-1]]:
                q.pop()
            q.append(i)
        res.append(nums[q[0]])

        return res
