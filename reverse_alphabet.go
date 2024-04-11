package sprint

func ReverseAlphabet(step int) string {
	result := ""
	

	if step <= 0 {
		for i := 122; i >= 97; i-- {
			result += string(rune(i))

		}
	}else{

	for i := 122; i >= 97; i -= step {
		result += string(rune(i))

	}
}

	return result

}
