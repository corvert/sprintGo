package sprint

func FromRoman(s string) int {
	result := 0

	symbolsMap := map[string]int{
		"I": 1,
		"V": 5,
		"X": 10,
		"L": 50,
		"C": 100,
		"D": 500,
		"M": 1000,
	}

	prev := ""

	for _, v := range s {
		if symbolsMap[string(v)] > symbolsMap[prev] {
			result = result - symbolsMap[prev]
			result = result + (symbolsMap[string(v)] - symbolsMap[prev])
		} else {
			result += symbolsMap[string(v)]
		}
		prev = string(v)
	}

	return result

}
