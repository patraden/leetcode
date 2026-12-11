from typing import List


class Solution:
    def numberOfSubarrays(self, nums: List[int], k: int) -> int:
        p = [1]
        odds = res = 0
        for i, num in enumerate(nums):
            if num % 2 == 1:
                odds += 1
                p.append(0)

            p[odds] += 1
            if odds >= k:
                res += p[odds - k]

        return res
