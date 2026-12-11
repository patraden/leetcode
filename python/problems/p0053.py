#  https://leetcode.com/problems/maximum-subarray/
from typing import List

import pytest


class Solution:
    def maxSubArray(self, nums: List[int]) -> int:
        _max = prev = nums[0]
        for i in range(1, len(nums)):
            current = max(prev + nums[i], nums[i])
            _max = max(current, _max)
            prev = current
        return _max


@pytest.mark.parametrize(
    ("nums", "want"),
    [
        ([-2, 1, -3, 4, -1, 2, 1, -5, 4], 6),
        ([1], 1),
        ([5, 4, -1, 7, 8], 23),
    ],
)
def test_max_sub_array(nums, want):
    assert Solution().maxSubArray(nums) == want
