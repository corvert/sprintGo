package sprint

func ToCapitalCase(s string) string {
	result := []rune(s)
	isWord := false

	for i, r := range result {
	
		if r >= 'a' && r <= 'z' {
			if !isWord {
				result[i] = r - ('a' - 'A')
			}
			isWord = true
		} else {
			isWord = false
		}
		result[i] = r
	}

	return string(result)

}
