package sprint

func NthFibonacci(index int) int {

	a := 0
	b:= 1
	var c int
	
	if index < 0{
		return -1
	}

	if index == 0{
		return a
	}

	for i := 2; i <= index; i++ {
		c = a+b
		a= b
		b = c
		
	}
	return b

}
