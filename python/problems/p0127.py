from queue import SimpleQueue
from typing import List

import pytest


class Solution:
    def ladderLength(self, beginWord: str, endWord: str, wordList: List[str]) -> int:
        def diff_one(s, k):
            res = 0
            for i in range(len(s)):
                res += s[i] != k[i]
                if res > 1:
                    return False
            return res == 1

        if endWord not in wordList:
            return 0

        q = SimpleQueue()

        q.put(beginWord)
        distances = {beginWord: 0}

        while q.qsize() > 0:
            s = q.get()
            for w in wordList:
                if w not in distances and diff_one(w, s):
                    q.put(w)
                    distances[w] = distances[s] + 1
                    if w == endWord:
                        return distances[w] + 1
        return 0


@pytest.mark.parametrize(
    ("beginWord", "endWord", "wordList", "want"),
    [
        ("hit", "cog", ["hit", "hot", "dot", "dog", "lot", "log", "cog"], 5),
        ("hit", "cog", ["hot", "dot", "dog", "lot", "log"], 0),
        ("hit", "cog", ["hot", "hoy", "coy", "cog"], 5),
        ("hot", "dog", ["hot", "dog"], 0),
    ],
)
def test_ladder_length(beginWord, endWord, wordList, want):
    assert Solution().ladderLength(beginWord, endWord, wordList) == want
