import (
    "sort"
    "strings"
)

func isAnagram(s string, t string) bool {
	if len(s) != len(t){
		return false
	}
	rune_s := []rune(s)
	rune_t := []rune(t)
	sort.Slice(rune_s, func(i, j int) bool {
        return rune_s[i] < rune_s[j]
    })
		sort.Slice(rune_t, func(i, j int) bool {
        return rune_t[i] < rune_t[j]
    })
	if string(rune_s) == string(rune_t){
		return true
	}
	return false
}
