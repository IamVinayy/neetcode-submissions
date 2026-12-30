import (
    // "sort"
    "maps"
)

func isAnagram(s string, t string) bool {
		if len(s) != len(t){
		return false
	}
	rune_s := []rune(s)
	rune_t := []rune(t)
	
	mapS := make(map[rune]int)
	for _, n := range rune_s {
		mapS[n]++
	}
	fmt.Println(mapS)

	mapT := make(map[rune]int)
	for _, n := range rune_t {
		mapT[n]++
	}
	fmt.Println(mapT)

	isEqual := maps.Equal(mapS, mapT)
	fmt.Println(isEqual)
	if isEqual{
		return true
	}

	return false
}
