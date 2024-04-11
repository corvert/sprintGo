package sprint

func Countdown(n int) string {

	result := ""

	if n == 0 {
		return "0!"
	}

	if n%2 == 0 {
		for i := n; i > 0; i -= 2 {
			result += string(rune('0'+i)) + ", "
		}
		return result + "0!"

	}

	for i := n; i >= 0; i -= 2 {
		result += string(rune('0'+i)) + ", "
	}
	return result + "0!"
}
