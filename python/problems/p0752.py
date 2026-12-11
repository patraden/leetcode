from queue import SimpleQueue
from typing import List


class Solution:
    def openLock(self, deadends: List[str], target: str) -> int:
        def moves(wheels: str):
            for i in range(len(wheels)):
                for delta in (1, -1):
                    digit = int(wheels[i])
                    yield wheels[:i] + str((digit + delta) % 10) + wheels[i + 1 :]

        s = "0000"

        distances = {end: -1 for end in deadends}
        if s in distances:
            return -1
        distances[s] = 0

        q = SimpleQueue()
        q.put(s)

        while not q.empty():
            n = q.get()
            if n == target:
                return distances[n]
            for w in moves(n):
                if w not in distances:
                    q.put(w)
                    distances[w] = distances[n] + 1
        return -1
