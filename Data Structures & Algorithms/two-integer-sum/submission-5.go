func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)

    for i , num := range nums {
        diff := target - num 

        if prevIdx, exists := seen[diff]; exists {
            return []int{prevIdx,i}
        }
        seen[num] = i 
    }
    return []int{}
}
