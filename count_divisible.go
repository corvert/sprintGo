package sprint

func CountDivisible(from, to, step, divisor int) int {

	count := 0;

	if step <= 0{
		return 0
	}
	if divisor == 0 {
		return 0
	}

	for i := from; i < to; i+=step{
		if (i % divisor == 0){
			count++
		}
	
	}
	return count
}