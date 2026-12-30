func twoSum(nums []int, target int) []int {
	numMap := make(map[int]int)

	for i, n := range nums {
		diff := target - n 
		if idx, check := numMap[diff]; check {
			return []int{idx,i} 
		}
		numMap[n] = i
	}
	return nil
}
