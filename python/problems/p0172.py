class Solution:
    def trailingZeroes(self, n: int) -> int:
        res, pow = 0, 5
        while pow <= n:
            res += n // pow
            pow *= 5
        return res
