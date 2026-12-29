import (
    "slices"
)

func hasDuplicate(nums []int) bool {
	slices.Sort(nums)

	for i, n := range nums {
		if i == 0 {
			continue
		}
		if n == nums[i-1] {
			return true
		}
	}
	return false
}