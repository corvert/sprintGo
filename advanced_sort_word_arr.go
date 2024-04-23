package sprint



func AdvancedSortWordArr(a []string, f func(a, b string) int) []string {
	

	for i := 0; i < len(a); i++ {
		for j := i+1; j < len(a); j++ {
			if f(a[i], a[j]) > 0 {
				a[i], a[j] = a[j], a[i]
			}
			
		}
		
	}
	return a

}


func StrCompare(a, b string) int {

	if a == b{
		return 0
	}else if a > b{
		return 1
	}else{
		return -1
	}

}
