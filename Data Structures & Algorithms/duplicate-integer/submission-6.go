func hasDuplicate(nums []int) bool {
    seen := make(map[int]int)
	for i, n := range nums {
		if _, ok := seen[n]; ok {
			return true
		}
		seen[n] = i
	}
	return false
}
