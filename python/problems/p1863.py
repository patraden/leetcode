from functools import reduce
from itertools import combinations
from operator import xor
from typing import List


class Solution:
    def subsetXORSum(self, nums: List[int]) -> int:
        n = len(nums)
        s = reduce(xor, nums)
        res = 0
        res += s

        if n % 2 == 0:
            for t in combinations(nums, n // 2):
                res += reduce(xor, t)
            n -= 1

        for k in range(1, n // 2 + 1):
            for t in combinations(nums, k):
                e = reduce(xor, t)
                res += e
                res += e ^ s

        return res
