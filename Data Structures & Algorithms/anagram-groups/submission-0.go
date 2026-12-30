import "slices"

func groupAnagrams(strs []string) [][]string {
	groups := make(map[string][]string)

	for _,word := range strs {
		//make a copy of each word 
		b := []byte(word)
		slices.Sort(b)
		sortedKey := string(b)

		//append the original word under 
		groups[sortedKey] = append(groups[sortedKey],word)

	}
	result := make([][]string, 0, len(groups))

	for _, group := range groups {
		result = append(result, group)
	}

	return result
}
