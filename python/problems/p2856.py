import heapq
from typing import List


class Solution:
    def minLengthAfterRemovals(self, nums: List[int]) -> int:
        distinct, duplicates = [], []

        prev = None
        duplicates_indexes = []
        for curr in nums + [None]:
            if curr == prev:
                distinct[-1] += 1
                continue
            if distinct and distinct[-1] > 1:
                heapq.heappush(duplicates, (-distinct[-1], len(distinct) - 1))
                duplicates_indexes.append(len(distinct) - 1)
            distinct.append(1)
            prev = curr
        distinct.pop()

        # no duplicates is the simplest scenario
        if not duplicates_indexes:
            return len(distinct) % 2

        end_idx = None
        for idx in duplicates_indexes:
            while distinct[idx] > 1 and duplicates:
                top_freq, top_idx = heapq.heappop(duplicates)
                if top_idx <= idx:
                    continue
                distinct[idx] -= 1
                distinct[top_idx] -= 1
                if -top_freq > 2:
                    heapq.heappush(duplicates, (top_freq + 1, top_idx))

            if not duplicates:
                end_idx = idx
                break

        if distinct[end_idx] >= len(distinct) - 1:
            return distinct[end_idx] - len(distinct) + 1
        else:
            return (len(distinct) - distinct[end_idx] + 1) % 2


class SolutionFast:
    """
    We store the count of the element that occurs maximum number of times.
    Notice that if the count of max occuring element is less than n/2 times,
    then the element can be cancelled by remaining elements
    (It is given that elements are sorted in non-decreasing order.
    Hence, all remaining elements will be cancelled amongst themselves).
    In this case, if array size is even, then we say that ans is 0 and 1 incase the array size is odd.
    Because after cancelling all elements, 1 element is still remaining at the end.
    If the element occurs more than n/2 times, so now it cannot cancel all elements.
    But it will still cancel all remaining elements.
    How many elements are remaining? The elements remaining are (n - maxi). So elements left are maxi - (n - maxi) = 2*maxi - n;
    """

    def minLengthAfterRemovals(self, nums: List[int]) -> int:
        d = {}
        for num in nums:
            d[num] = d.setdefault(num, 0) + 1

        _max = 1
        for f in d:
            _max = max(_max, d[f])

        if _max <= len(nums) // 2:
            return len(nums) % 2
        return 2 * _max - len(nums)
