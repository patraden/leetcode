from typing import List


class Solution:
    def maxProfitAssignment(self, difficulty: List[int], profit: List[int], worker: List[int]) -> int:
        pd = []
        mp = 0
        for d, p in sorted(zip(difficulty, profit)):
            mp = max(mp, p)
            pd.append((d, mp))

        res = 0
        for w in worker:
            lo, hi = 0, len(pd)
            while lo < hi:
                mi = (lo + hi) // 2
                if pd[mi][0] > w:
                    hi = mi
                else:
                    lo = mi + 1

            res += pd[lo - 1][1] if lo > 0 else 0

        return res


class SolutionMemo:
    def maxProfitAssignment(self, difficulty: List[int], profit: List[int], worker: List[int]) -> int:
        mxa = max(worker)
        dp = [0] * (mxa + 1)

        n = len(difficulty)
        for i in range(n):
            if difficulty[i] <= mxa:
                dp[difficulty[i]] = max(profit[i], dp[difficulty[i]])

        for i in range(1, mxa + 1):
            dp[i] = max(dp[i], dp[i - 1])

        res = 0
        for w in worker:
            res += dp[w]

        return res
