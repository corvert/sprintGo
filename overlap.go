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



	swapped := true
	j := 0
	var temp int

	for swapped {
		swapped = false
		j++
		for i := 0; i < len(result)-j; i++ {
			if result[i] > result[i+1] {
				temp = result[i]
				result[i] = result[i+1]
				result[i+1] = temp
				swapped = true
			}
		}
	}

	return result

}