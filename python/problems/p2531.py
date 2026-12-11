import pytest


class Solution:
    def isItPossible(self, word1: str, word2: str) -> bool:

        dict_word1, dict_word2 = {}, {}
        for _ in word1:
            dict_word1[_] = dict_word1.get(_, 0) + 1

        for _ in word2:
            dict_word2[_] = dict_word2.get(_, 0) + 1

        if abs(len(dict_word1) - len(dict_word2)) > 2:
            return False

        dict_word1_len = len(dict_word1)
        dict_word2_len = len(dict_word2)

        for l in dict_word1:
            for r in dict_word2:
                word1_len = dict_word1_len
                word2_len = dict_word2_len
                if l != r:
                    if dict_word1[l] == 1:
                        word1_len -= 1
                    if l not in dict_word2:
                        word2_len += 1

                    if dict_word2[r] == 1:
                        word2_len -= 1
                    if r not in dict_word1:
                        word1_len += 1

                if word1_len == word2_len:
                    return True

        return False


@pytest.mark.parametrize(
    ("word1", "word2", "want"),
    [
        ("ac", "b", False),
        ("abcc", "aab", True),
        ("abcde", "fghij", True),
        ("aa", "ab", False),
    ],
)
def test_is_it_possible(word1, word2, want):
    assert Solution().isItPossible(word1, word2) == want
