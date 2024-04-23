package sprint

func IsSorted(f func(a, b string) int, arr []string) bool {

	return isSortedAsc(f, arr)|| isSortedDesc(f, arr)
}

func isSortedDesc(f func(a string, b string) int, arr []string) bool {

	for i := range arr {
		if i > 0 && f(arr[i-1], arr[i]) < 0 {
			return false
		}
	}
	return true
}

func isSortedAsc(f func(a string, b string) int, arr []string) bool {
	for i := 1; i < len(arr); i++ {
		if f(arr[i-1], arr[i]) > 0  {
			return false
		} 
	}
	return true
}



func StrCompare(a, b string) int {

	if a < b {
		return -1
	} else if a > b {
		return 1
	}
	return 0
}
