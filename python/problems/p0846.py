from collections import Counter
from typing import List


class Solution:
    def isNStraightHand(self, hand: List[int], groupSize: int) -> bool:
        if len(hand) % groupSize != 0:
            return False

        counter = Counter(hand)
        for card in hand:
            start = card
            while counter[start - 1]:
                start -= 1

            while counter[start]:
                for i in range(groupSize):
                    if not counter[start + i]:
                        return False
                    counter[start + i] -= 1
        return True
