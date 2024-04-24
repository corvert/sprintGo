package sprint

func Overlap(arr1, arr2 []int) []int {

	result := []int{}
	
	seen := map[int]int{}

	for _, num2 := range arr2{
		seen[num2]++
	}


	for _, num1 := range arr1 {
	
		
			if seen[num1]>0{
				result = append(result, num1)
				seen[num1]--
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