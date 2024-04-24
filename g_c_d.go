package sprint

func GCD(a, b int) int {

	if a==b{
		return a
	}

	if b==0{
		return a
	}

	res := 0

	for i := 1; i < b; i++ {
		
		if a%i == 0 && b%i == 0 {
			

			res = i
		}

	}
	return res
}
