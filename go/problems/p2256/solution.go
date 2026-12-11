package p2256

func minimumAverageDifference(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	s := 0
	for _, num := range nums {
		s += num
	}

	ans := 0
	p := nums[0]
	s -= nums[0]

	m := p
	if len(nums) > 1 {
		m = abs(p - s/(len(nums)-1))
	}

	for i := 1; i < len(nums); i++ {
		p += nums[i]
		s -= nums[i]

		if i == len(nums)-1 && abs(p/len(nums)) < m {
			ans = i
		}

		if i < len(nums)-1 && abs(p/(i+1)-s/(len(nums)-1-i)) < m {
			m = abs(p/(i+1) - s/(len(nums)-1-i))
			ans = i
		}

	}

	return ans
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
