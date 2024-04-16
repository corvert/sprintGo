package sprint

func ToCapitalCase(s string) string {
	result := []rune(s)
	isWord := false

	for i, r := range result {
	
		if (r >= 'a' && r <= 'z') || (r>='A' && r<='Z') {
			if !isWord {
				if r>='a' && r<='<'{
				result[i] = r - ('a' - 'A')
				}
			}
			isWord = true
		} else {
			isWord = false
		}
		result[i] = r
	}

	return string(result)

}
