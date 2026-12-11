from typing import List


class Solution:
    def permuteUnique(self, nums: List[int]) -> List[List[int]]:
        res = {}
        n = len(nums)

        def permute_helper(prefix_idx=None, prefix_nums=None, prefix_str=None):
            prefix_idx = prefix_idx or []
            prefix_nums = prefix_nums or []
            prefix_str = prefix_str or ""
            if len(prefix_idx) == len(nums):
                if prefix_str not in res:
                    res[prefix_str] = prefix_nums

            for i in range(n):
                if i in prefix_idx:
                    continue
                prefix_idx.append(i)
                prefix_nums.append(nums[i])
                permute_helper(
                    prefix_idx.copy(),
                    prefix_nums.copy(),
                    prefix_str + "," + str(nums[i]) if prefix_str else str(nums[i]),
                )
                prefix_idx.pop()
                prefix_nums.pop()

        permute_helper()
        return list(res.values())
