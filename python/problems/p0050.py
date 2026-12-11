from functools import lru_cache


class Solution:
    @lru_cache
    def myPow(self, x: float, n: int) -> float:
        res = pow(x, n // 2) * pow(x, n // 2)
        if n % 2 == 1:
            return res * x
        return res
