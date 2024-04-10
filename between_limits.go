package sprint




func BetweenLimits(from, to rune) string {
	result := ""
	if from > to{
		from, to = to, from
	}
		for i := from+1; i < to; i++ {
			result += string(i)
	}
	
	return result
}

