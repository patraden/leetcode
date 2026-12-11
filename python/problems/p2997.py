from typing import List


class Solution:
    def minOperations(self, nums: List[int], k: int) -> int:
        s = 0
        for num in nums:
            s ^= num
        s ^= k
        return bin(s).count("1")
