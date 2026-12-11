from typing import List


class Solution:
    def largestLocal(self, grid: List[List[int]]) -> List[List[int]]:
        res = []
        for i in range(1, len(grid) - 1):
            for j in range(1, len(grid) - 1):
                if j == 1:
                    row = []
                mx = 0
                for di in (-1, 0, 1):
                    for dj in (-1, 0, 1):
                        mx = max(mx, grid[i + di][j + dj])
                row.append(mx)
                if j == len(grid) - 2:
                    res.append(row)

        return res
