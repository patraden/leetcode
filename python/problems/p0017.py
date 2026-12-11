from typing import List


class Solution:
    h = ["", "", "abc", "def", "ghi", "jkl", "mno", "pqrs", "tuv", "wxyz"]

    def letterCombinations(self, digits: str) -> List[str]:
        def btr(d, prefix=None):
            nonlocal res
            prefix = prefix or []

            if len(d) == 0:
                return

            if len(prefix) == len(d):
                v = "".join(prefix)
                res.append(v)
                return

            i = int(d[len(prefix)])
            for c in self.h[i]:
                prefix.append(c)
                btr(d, prefix)
                prefix.pop()

        res = []
        btr(digits)

        return res
