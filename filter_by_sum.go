package sprint


func FilterBySum(arr [][]int, limit int) [][]int {
	result := [][]int{}

	

	for i := 0; i < len(arr); i++ {
		sum := 0
		for j := 0; j < len(arr[i]); j++ {
			sum += arr[i][j]
		}
		fmt.Println(sum)
		if sum >= limit {
			result = append(result, arr[i])
		}
	}
	return result

}
