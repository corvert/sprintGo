package sprint

func StrToInt(s string) int {

	num := 0
	sign := 1

	for i, digit := range s {
		if i == 0 && (digit == '+' || digit == '-') {
			if digit == '-' {
				sign = -1
			}
			continue
		}

		if digit >= '0' && digit <= '9' {
			num = num*10 + int(digit-'0')
		} else {
			return 0
		}
	}
	return num * sign
}
