from typing import List

import pytest


class Solution:
    def findLadders(self, beginWord: str, endWord: str, wordList: List[str]) -> List[List[str]]:
        def diff_one(s, k):
            return sum(map(lambda t: t[0] != t[1], zip(s, k))) == 1

        all_paths = []
        visited = {beginWord}
        layer = {beginWord}
        previous = {beginWord: None}

        if endWord not in wordList:
            return all_paths

        while layer and endWord not in layer:
            new_layer = set()
            for s in layer:
                for w in wordList:
                    if w not in visited and w not in layer and diff_one(w, s):
                        previous.setdefault(w, set()).add(s)
                        new_layer.add(w)

                for v in layer:
                    visited.add(v)
            layer = new_layer

        if endWord not in layer:
            return all_paths

        path = [endWord]

        def backtrack(previous_nodes):
            nonlocal all_paths, path

            if previous_nodes is None:
                all_paths.append(path[::-1])
                return

            for n in previous_nodes:
                path.append(n)
                backtrack(previous[n])
                path.pop()

        backtrack(previous[endWord])
        return all_paths


@pytest.mark.parametrize(
    ("begin_word", "end_word", "word_list", "want"),
    [
        (
            "hit",
            "cog",
            ["hit", "hot", "dot", "dog", "lot", "log", "cog"],
            [["hit", "hot", "dot", "dog", "cog"], ["hit", "hot", "lot", "log", "cog"]],
        ),
        ("hit", "cog", ["hot", "dot", "dog", "lot", "log"], []),
        ("hit", "cog", ["hot", "hoy", "coy", "cog"], [["hit", "hot", "hoy", "coy", "cog"]]),
        ("hot", "dog", ["hot", "dog"], []),
    ],
)
def test_find_ladders(begin_word, end_word, word_list, want):
    assert sorted(Solution().findLadders(begin_word, end_word, word_list)) == sorted(want)
