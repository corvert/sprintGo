package sprint

import (
	"sort"
	"strings"
)

func AreAnagrams(str1, str2 string) bool {

	//str1 = strings.ReplaceAll(str1, " ", "")
	//str1 = strings.ReplaceAll(str1, "[^a-zA-Z]", "")
	//str1 = strings.ToLower(str1)
	str2 = strings.ReplaceAll(str2, " ", "")
	str2 = strings.ReplaceAll(str2, "[^a-zA-Z]", "")
	str2 = strings.ToLower(str2)

	str1 = strings.ToLower(strings.ReplaceAll(str1, " ", ""))

	s1 := strings.Split(str1, "")
	s2 := strings.Split(str2, "")

	sort.Strings(s1)
	sort.Strings(s2)

	if len(s1) != len(s2) {
		return false
	}

	for i := 0; i < len(s1); i++ {
		if s1[i] != s2[i] {
			return false
		}

	}

	return true

}
