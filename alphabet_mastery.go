package sprint


func AlphabetMastery(n int) string {
	result := ""
	startingPoint := 97

	for i := 0; i <= n; i++ {
		result += string(rune(startingPoint+i))
		
	}

return result
}
