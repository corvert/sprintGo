package sprint

func ToThePowerIterative(n int, power int) int {

	if power <= 0 {
		return 0
	}

	sum := 1

	for power > 0 {

		if power&1 == 1 {
			sum = sum * n
		}

		power = power >> 1
		n = n * n

	}

	return sum

}
