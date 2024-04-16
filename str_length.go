package sprint

func StrLength(s string) []int {
	//sArray := []rune(s)
	result := []int{}

	runeCount := 0
	byteSize := 0

	for _, runeByteSize := range s {
		byteSize += len(string(runeByteSize))
		runeCount++
	}


	result = append(result, runeCount)
	result = append(result, byteSize)

	return result

}
