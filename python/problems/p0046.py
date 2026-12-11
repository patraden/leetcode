from typing import List


class Solution:
    def permute(self, nums: List[int]) -> List[List[int]]:
        res = []

        def permute_helper(prefix=None):
            prefix = prefix or []
            if len(prefix) == len(nums):
                res.append(prefix)

            for num in nums:
                if num in prefix:
                    continue
                prefix.append(num)
                permute_helper(prefix.copy())
                prefix.pop()

        permute_helper()
        return res
