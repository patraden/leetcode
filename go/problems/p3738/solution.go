package p3738

func longestSubarray(nums []int) int {
	if len(nums) == 1 {
		return 1
	}

	i, j, res := 0, 0, 0
	dp := make([][2]int, len(nums))

	for i < len(nums) {
		j = i
		l := 1
		dp[j][0] = l
		for j+1 < len(nums) && nums[j+1] >= nums[j] {
			l++
			j++
			dp[j][0] = l
		}
		i = j + 1
	}

	i, j = len(nums)-1, len(nums)-1
	for i > -1 {
		j = i
		l := 1
		dp[j][1] = l
		for j-1 > -1 && nums[j-1] <= nums[j] {
			l++
			j--
			dp[j][1] = l
		}
		i = j - 1
	}

	for i := range len(nums) {
		if i > 0 {
			res = max(res, dp[i-1][0]+1)
		}
		if i < len(nums)-1 {
			res = max(res, dp[i+1][1]+1)
		}
		if i > 0 && i < len(nums)-1 && nums[i-1] <= nums[i+1] {
			res = max(res, dp[i-1][0]+1+dp[i+1][1])
		}
	}

	return res
}
