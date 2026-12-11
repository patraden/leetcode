from functools import cache
from typing import List, Set


class Solution:
    def scoreOfStudents(self, s: str, answers: List[int]) -> int:
        @cache
        def scores(i, j) -> Set[int]:
            if j - i == 1:
                return {int(s[i])}

            res = set()
            for sign_index in range(i + 1, j, 2):
                for num1 in scores(i, sign_index):
                    for num2 in scores(sign_index + 1, j):
                        num = num1 + num2 if s[sign_index] == "+" else num1 * num2
                        if num <= 1000:
                            res.add(num)
            return res

        exact_answer = eval(s)
        good_answers = [num for num in answers if num in scores(0, len(s))]
        return sum([5 if num == exact_answer else 2 for num in good_answers])
