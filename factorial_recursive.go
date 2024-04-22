package sprint

func FactorialRecursive(n int) int {


	
	if (n == 0){
		return 0
	}

	return n*FactorialIterative(n-1)
}