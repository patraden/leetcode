from collections import Counter
from typing import List


class Solution:
    def subarraysDivByK(self, nums: List[int], k: int) -> int:
        p = res = 0
        counter = Counter()
        counter[0] = 1

        for i in range(len(nums)):
            num = nums[i]
            p += num
            p %= k
            if counter[p]:
                res += counter[p]
            counter[p] += 1
        return res
