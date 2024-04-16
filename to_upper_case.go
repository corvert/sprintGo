package sprint

func ToUpperCase(s string) string {

	result := []rune(s)

	for i, v := range s {
		if v >= 'a' && v <= 'z' {
			result[i] = v - ('a' - 'A')
		}
	}

	return string(result)

}
