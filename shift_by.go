package sprint



func ShiftBy(r rune, step int) rune {
	newPos := int(r - 'a')
	
	newPos = (newPos + step)%26

	if newPos < 0 {
		newPos += 26
	}


return rune('a' + newPos)

}

