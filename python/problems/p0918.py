from typing import List

import pytest


class Solution:
    def maxSubarraySumCircular(self, nums: List[int]) -> int:
        pres = nres = pprev = nprev = nums[0]
        s = sum(nums)

        for i in range(1, len(nums)):
            pcur = max(pprev + nums[i], nums[i])
            ncur = min(nprev + nums[i], nums[i])
            pres = max(pcur, pres)
            nres = min(ncur, nres)
            pprev = pcur
            nprev = ncur

        if nres != s:
            return max(pres, s - nres)
        return pres


LONG_NUMS = [
    -9, 14, 24, -14, 12, 18, -18, -10, -10, -23, -2, -23, 11, 12, 18, -9, 9, -29, 12, 4, -8, 15, 11, -12, -16, -9, 19, -12, 22, 16,
]


@pytest.mark.parametrize(
    ("nums", "want"),
    [
        ([-2, -3, 4, -1, -2, 1, 5, -3], 7),
        ([1, -2, 2, -2, 3], 4),
        ([1, -2, 3, -2], 3),
        ([5, -3, 5], 10),
        ([5], 5),
        ([-3, -2, -3], -2),
        ([-2, 4, -5, 4, -5, 9, 4], 15),
        ([0, 5, 8, -9, 9, -7, 3, -2], 16),
        (LONG_NUMS, 99),
    ],
)
def test_max_subarray_sum_circular(nums, want):
    assert Solution().maxSubarraySumCircular(nums) == want
