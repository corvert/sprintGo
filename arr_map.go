package sprint

func ArrMap(f func(int) bool, a []int) []bool {
	result := make([]bool, len(a))

	for i, v := range a{
		result[i] =f(v)
	}

	return result

}


func IsPrime(n int) bool {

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

func IsNegative(n int) bool {
	if n < 0{
		return true
	}
	return false

}