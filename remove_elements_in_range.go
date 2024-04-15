package sprint





func RemoveElementsInRange(arr []float64, from, to int) []float64 {

	
	if from <0 {
		return arr
	}
	if to <0 {
		return arr
	}
	
	if from > to {
		from, to = to, from
	}


	if to > len(arr){
		to = len(arr)
	}




	arr = append(arr[:from], arr[to:]...)

	return arr
}
