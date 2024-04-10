package sprint

func FindDividend(from, to, divisor int) int {

	result := 0

	if divisor == 0 {
		result = -1
	}

	if from < to {
		result = -1
	}

	for i := from; i < to; i++ {
		if i%divisor == 0 {
			result = i
			break
		}
		if result == 0 {
			result = -1
		}

	}

	return result
}
