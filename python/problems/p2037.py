from functools import reduce
from typing import List


class Solution:
    def minMovesToSeat(self, seats: List[int], students: List[int]) -> int:
        return reduce(lambda x, y: x + y, map(lambda t: abs(t[0] - t[1]), zip(sorted(seats), sorted(students))))
