package sprint

func FactorialIterative(n int) int {

	if n < 1 {
		return 0

	}

	sum := 1

	for i := 2; i <= n; i++ {
		sum *= i
	}

	return sum
}
