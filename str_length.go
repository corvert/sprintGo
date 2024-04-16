package sprint

import "unicode/utf8"

func StrLength(s string) []int {
	result := []int{}
	sLen := len(s)
	byteLen := utf8.RuneCountInString(s)

	
	result = append(result, sLen)
	result = append(result, int(byteLen))

	return result

}