package sprint

func Countdown(n int) string {

	result := ""

	for i := n; i >= 0; i -= 2 {
		result += string(rune('0'+i)) + ", "
	}
	return result + "0!"
}
