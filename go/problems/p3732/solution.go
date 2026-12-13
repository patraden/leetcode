package p3732

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func maxProduct(nums []int) int64 {
	m := [2]int{
		min(abs(nums[0]), abs(nums[1])),
		max(abs(nums[0]), abs(nums[1])),
	}

	for _, num := range nums[2:] {
		if abs(num) > m[1] {
			m[0], m[1] = m[1], abs(num)
		} else if abs(num) > m[0] {
			m[0] = abs(num)
		}

	}

	return 100_000 * int64(m[0]) * int64(m[1])
}
