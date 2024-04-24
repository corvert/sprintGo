package sprint

func LongestClimb(arr []int) []int {

	subArr := []int{}
	tempArr := []int{}

	for i := 0; i < len(arr)-1; i++ {

		if arr[i] < arr[i+1]{
	
		
		tempArr = append(tempArr, arr[i])
		}else{
			tempArr = append(tempArr, arr[i])
			if len(tempArr)>len(subArr){
				subArr = tempArr
			}
			tempArr = nil
		}
		
	}

	if len(tempArr)> len(subArr){
		subArr = append(subArr, arr[len(arr)-1])
	}
	return subArr

}