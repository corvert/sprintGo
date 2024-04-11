package sprint

func AlphaNumber(n int) string {
	result := ""

	if n == 0{
		result = "a"
	}

	if n < 0 {
		result += "-"
		n *= -1
	}

	slc := []int{}
	for n > 0 {
		slc = append(slc, n%10)
		n = n / 10

	}

	for i := len(slc) - 1; i >= 0; i-- {

		result += string(rune('a' + slc[i]))

	}

	return result

}
