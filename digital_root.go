package sprint

func DigitalRoot(n int) int {

	
	var sum int

	for sum > 9 || n > 0{
		if n==0{
			n = sum
			sum = 0
		}
		sum += n %10
		n/=10

	}
return sum
}