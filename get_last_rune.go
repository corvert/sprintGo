package sprint



func GetLastRune(s string) rune {

	slice := []rune(s)
	result := slice[len(slice)-1]
	
	return result

}