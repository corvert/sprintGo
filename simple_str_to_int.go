package sprint

func SimpleStrToInt(s string) int {

	num := 0

	for _, digit := range s {
		if digit >= '0' && digit <= '9' {
			num = num*10 + int(digit-'0')
		} else{
			return 0
		}

	}
	return num
}
