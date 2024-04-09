package sprint

func ReverseAlphabetValue(ch rune) rune {

	if ch >= 'a' && ch <= 'z'{
		newPos := 'z' - (ch - 'a')
		return newPos
	}

	return ch
}



