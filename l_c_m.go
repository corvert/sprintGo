package sprint

func LCM(a, b int) int {

	res := 0

	for i:=1; true; i++{
		if (b*i)%a == 0{
			res = b*i
			break
		}
	}
return res
}