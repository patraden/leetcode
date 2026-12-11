from typing import List


class Solution:
    def generateParenthesis(self, n: int) -> List[str]:
        res = []

        def brackets_sequence_generate(open_left: int, close_left: int, prefix="") -> None:
            if open_left == close_left == 0:
                res.append(prefix)
                return
            if prefix == "" or open_left == close_left:
                brackets_sequence_generate(open_left - 1, close_left, prefix + "(")
            elif open_left == 0:
                brackets_sequence_generate(open_left, close_left - 1, prefix + ")")
            else:
                brackets_sequence_generate(open_left - 1, close_left, prefix + "(")
                brackets_sequence_generate(open_left, close_left - 1, prefix + ")")

        brackets_sequence_generate(open_left=n, close_left=n)
        return res
