package p3872

func longestArithmetic(nums []int) int {
	if len(nums) <= 2 {
		return len(nums)
	}

	res := 3
	n := len(nums)
	l := make([]int, n)
	r := make([]int, n)

	l[0], l[1] = 1, 2
	for i := 2; i < n; i++ {
		if nums[i]-nums[i-1] == nums[i-1]-nums[i-2] {
			l[i] = l[i-1] + 1
		} else {
			l[i] = 2
		}

		if i == n-1 {
			res = max(res, l[i])
		} else {
			res = max(res, l[i]+1)
		}
	}

	r[n-1], r[n-2] = 1, 2
	for i := n - 3; i > -1; i-- {
		if nums[i]-nums[i+1] == nums[i+1]-nums[i+2] {
			r[i] = r[i+1] + 1
		} else {
			r[i] = 2
		}

		if i == 0 {
			res = max(res, r[i])
		} else {
			res = max(res, r[i]+1)
		}
	}

	for i := 1; i < n-1; i++ {
		if (nums[i+1]-nums[i-1])%2 != 0 {
			continue
		}
		m := (nums[i+1] - nums[i-1]) / 2
		left, right := 1, 1
		if i-1 > 0 && nums[i-1]-nums[i-2] == m {
			left = l[i-1]
		}
		if i+1 < n-1 && nums[i+2]-nums[i+1] == m {
			right = r[i+1]
		}
		res = max(res, left+1+right)
	}

	return res
}
