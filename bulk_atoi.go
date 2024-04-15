package sprint



func BulkAtoi(arr []string) []int {
	result := make([]int, len(arr))

	for i := 0; i < len(arr); i++ {
		str := arr[i]
		num := 0
		sign := 1
		for j := 0; j < len(str); j++ {
			digit := str[j]
			if j == 0 && (digit == '+' || digit == '-') {
				if digit == '-' {
					sign = -1
				}
				continue
			}
			if digit >= '0' && digit <= '9' {
				num = num*10 + int(digit-'0')
			} else {
				num = 0
				break
			}
		}
		result[i]= num*sign

	}

	return result

}
