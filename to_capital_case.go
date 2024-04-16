package sprint

func ToCapitalCase(s string) string {
	result := []rune(s)
	isWord := false

	for i, r := range result {

		if !isWord {
			if r >= 'a' && r <= 'z' {
				result[i] = r - ('a' - 'A')
			} else {
				result[i] = r
			}

		} else if r >= 'A' && r <= 'Z' {
			result[i] = r + ('a' - 'A')
		} else {
			result[i] = r
		}
		if r >='a' && r<='z' || r>='A'&&r<='Z'|| r>='0'&& r<='9'{
			isWord = true
		}else{
			isWord = false
		}
	}

	return string(result)

}
