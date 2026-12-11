class Solution:
    def judgeSquareSum(self, c: int) -> bool:
        from math import floor, sqrt

        for i in range(floor(sqrt(c)) + 1):
            if sqrt(c - i * i).is_integer():
                return True
        return False
