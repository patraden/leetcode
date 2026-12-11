from typing import List


class Solution:
    def maximumValueSum(self, nums: List[int], k: int, edges: List[List[int]]) -> int:
        flips = s = 0
        diff = float("inf")
        for num in nums:
            if (num ^ k) > num:
                flips += 1
                s += num ^ k
            else:
                s += num
            diff = min(diff, abs((num ^ k) - num))

        if flips % 2 == 0:
            return s
        return s - diff
