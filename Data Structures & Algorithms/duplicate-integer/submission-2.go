func hasDuplicate(nums []int) bool {
	seen := make(map[int]bool)

	for _, num := range nums {
		if seen[num]{
			return true
		}
		seen[num] = true // addes element to map for future check. 
	}

	return false
}
