package p2088

import (
	"slices"
)

func countPyramids(grid [][]int) int {
	n, m := len(grid), len(grid[0])
	res := 0

	dp := make([]int, m)
	dpp := make([]int, m)
	for i := n - 2; i > -1; i-- {
		for j := 1; j < m-1; j++ {
			if grid[i][j] == 1 &&
				grid[i+1][j] == 1 &&
				grid[i+1][j-1] == 1 &&
				grid[i+1][j+1] == 1 {
				dp[j] = 1 + min(dpp[j-1], dpp[j], dpp[j+1])
				res += dp[j]
			} else {
				dp[j] = 0
			}
		}
		dpp = slices.Clone(dp)
	}

	dp = make([]int, m)
	dpp = make([]int, m)
	for i := 1; i < n; i++ {
		for j := 1; j < m-1; j++ {
			if grid[i][j] == 1 &&
				grid[i-1][j] == 1 &&
				grid[i-1][j-1] == 1 &&
				grid[i-1][j+1] == 1 {
				dp[j] = 1 + min(dpp[j-1], dpp[j], dpp[j+1])
				res += dp[j]
			} else {
				dp[j] = 0
			}
		}
		dpp = slices.Clone(dp)
	}

	return res
}
