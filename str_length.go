package sprint

func StrLength(s string) []int {
	//sArray := []rune(s)
	result := []int{}


	sLen := 0

	for i := 0; i < len(s); i++ {
		sLen++
	}

	byteSize := len(s)

	result = append(result, sLen)
	result = append(result, byteSize)

	return result

}
