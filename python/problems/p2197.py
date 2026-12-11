from functools import cache
from typing import List


class Solution:
    @cache
    def gcd(self, a: int, b: int) -> int:
        if a < b:  # a >= b
            a, b = b, a
        return b if a % b == 0 else self.gcd(b, a % b)

    def replaceNonCoprimes(self, nums: List[int]) -> List[int]:
        stack = [nums[0]]
        for num in nums[1:]:
            curr = num
            while stack and self.gcd(curr, stack[-1]) > 1:
                prev = stack.pop()
                curr = curr * prev // self.gcd(curr, prev)
            stack.append(curr)
        return stack
