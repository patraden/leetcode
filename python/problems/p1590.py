from typing import List

import pytest


class Solution:
    def minSubarray(self, nums: List[int], p: int) -> int:

        s = sum(nums) % p
        if s == 0:
            return 0

        d = {0: [-1]}
        prefix = 0
        res = len(nums)

        for i, num in enumerate(nums):
            prefix += num
            prefix %= p
            d.setdefault(prefix, []).append(i)
            tail = (s - prefix) % p
            lead = p - tail if tail > 0 else 0
            if lead in d:
                sub = i - d[lead][-1]
                res = min(res, sub)
        return -1 if res == len(nums) else res


@pytest.mark.parametrize(
    ("nums", "p", "want"),
    [
        ([10, 15, 4, 2, 5, 55], 7, 0),
        ([6, 3, 5, 2], 9, 2),
        ([3, 1, 4, 2], 6, 1),
        ([1, 2, 3], 3, 0),
        ([1, 12, 5, 11, 17, 34, 4], 17, 2),
    ],
)
def test_min_subarray(nums, p, want):
    assert Solution().minSubarray(nums, p) == want
