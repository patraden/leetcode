package p0016

import (
	"sort"
)

// Brute force algo O(N^3)
func threeSumClosestBrute(nums []int, target int) int {
	res := nums[0] + nums[1] + nums[2]
	for i := range nums {
		for j := i + 1; j < len(nums); j++ {
			for m := j + 1; m < len(nums); m++ {
				if abs(target-nums[i]-nums[j]-nums[m]) < abs(target-res) {
					res = nums[i] + nums[j] + nums[m]
				}
			}
		}
	}

	return res
}

// Two pointers algo O(N*Log(N))
func twoSumClosesTwoPointers(nums []int, start, target int) int {
	p1, p2 := start, len(nums)-1
	s := nums[p1] + nums[p2]
	d := abs(target - s)

	for p1 < p2 {
		if d == 0 {
			return s
		}

		if abs(target-nums[p1]-nums[p2]) < d {
			d = abs(target - nums[p1] - nums[p2])
			s = nums[p1] + nums[p2]
		}

		if (nums[p1] + nums[p2]) > target {
			p2--
		} else {
			p1++
		}
	}

	return s
}

// Two pointers algo O(N*N*Log(N))
func threeSumClosesTwoPointers(nums []int, target int) int {
	s := nums[0] + nums[1] + nums[2]
	if len(nums) == 3 {
		return s
	}

	sort.Ints(nums)
	d := abs(target - s)

	var st int

	for i := 0; i < len(nums)-2; i++ {
		if d == 0 {
			return s
		}

		st = twoSumClosesTwoPointers(nums, i+1, target-nums[i])
		if abs(target-st-nums[i]) < d {
			d = abs(target - st - nums[i])
			s = st + nums[i]
		}
	}

	return s
}

func threeSumClosest(nums []int, target int) int {
	// return threeSumClosestBrute(nums, target)
	return threeSumClosesTwoPointers(nums, target)
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
