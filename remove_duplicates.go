package sprint

func RemoveDuplicates(arr []int) []int {

	res := make(map[int]bool)
	result := []int{}

	for _, v := range arr{
		if _, ok := res[v]; !ok{
			res[v] = true
			result = append(result, v)
		}
	}
	return result


}