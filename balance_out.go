package sprint



func BalanceOut(arr []bool) []bool {
	trueCount := 0
	falseCount := 0
	

	for i := 0; i < len(arr); i++ {
		if arr[i]{
			trueCount++
		}else{
			falseCount++
		}
	}
	diff := trueCount-falseCount
	if diff < 0 {
		diff *= -1
	}

	for i := 0; i < diff; i++ {
		if trueCount<falseCount{
			arr = append(arr, true)
		}else{
			arr = append(arr, false)
		}
		
	}
return arr
}