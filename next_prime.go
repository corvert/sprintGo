package sprint

func NextPrime(n int) int {

	nextPr := n-1
	i:= n +1

	for i> n{
		nextPr++
		if isPrime(nextPr){
			return nextPr
		}
		i++
	}
return nextPr
}

func isPrime(n int) bool {

	if n <2{
		return false
	}

	for i := 2; i <= n/2; i++ {
		if n %i == 0 {
			return false
		}
		
	}

	return true
}