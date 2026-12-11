from typing import List

import pytest


class Solution:
    def minimumSeconds(self, nums: List[int]) -> int:
        d = {}
        n = len(nums)

        for i, num in enumerate(nums):
            if num in d:
                si, ei, _max = d[num]
                d[num][1] = i
                d[num][2] = max(_max, (i - ei - 1))
            else:
                d[num] = [i, i, 0]  # first, last, max

        ans = n - 1
        for num in d:
            si, ei, _max = d[num]
            _max = max(_max, (si - ei - 1) % n)
            ans = min(ans, _max)

        return ans // 2 + ans % 2


@pytest.mark.parametrize(
    ("nums", "want"),
    [
        ([1, 2, 1, 2], 1),
        ([2, 1, 3, 3, 2], 2),
        ([5, 5, 5, 5], 0),
    ],
)
def test_minimum_seconds(nums, want):
    assert Solution().minimumSeconds(nums) == want
