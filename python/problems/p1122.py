from collections import Counter
from typing import List


class Solution:
    def relativeSortArray(self, arr1: List[int], arr2: List[int]) -> List[int]:
        h = set(arr2)
        counter = Counter()
        suffix = []

        for num in arr1:
            if num in h:
                counter[num] += 1
            else:
                suffix.append(num)

        res = []
        for num in arr2:
            res += [num] * counter[num]
        res += sorted(suffix)
        return res
