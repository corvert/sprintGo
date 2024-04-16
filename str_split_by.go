package sprint

func StrSplitBy(s, sep string) []string {
	result := []string{}

	word := ""
	sepIndex := 0

	for _, v := range s {
		word += string(v)

		if v == rune(sep[sepIndex]) {
			sepIndex++

			if sepIndex == len(sep){
			
			word = word[:len(word)-len(sep)]
			result = append(result, word)
			word = ""
			sepIndex = 0
			}
		}
	}
	if word != "" {
		result = append(result, word)
	}

	return result

}
