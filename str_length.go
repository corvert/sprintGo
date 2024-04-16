package sprint



func StrLength(s string) []int {
	result := []int{}
	sLen := len(s)
	byteLen := int64(len(s))

	
	result = append(result, sLen)
	result = append(result, int(byteLen))

	return result

}