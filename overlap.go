package sprint

func Overlap(arr1, arr2 []int) []int {

	result := []int{}
	feil := map[int]bool{}

	for _, v := range arr1{
		for _, w := range arr2{
			if v == w && !feil[v]{
				result = append(result, v)
				feil[v]= true
			}
		}
	}

	return result

}