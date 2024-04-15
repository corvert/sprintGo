package sprint

import "fmt"

func CombN(n int) []string {
	result := []string{}
	var generateCombinations func(combination string, start int)

	generateCombinations = func(combination string, start int) {
		if len(combination) == n {
			result = append(result, combination)
			return
		}

		for i := start; i <= 9; i++ {
			generateCombinations(combination+fmt.Sprintf("%d", i), i+1)
		}
	}

	generateCombinations("", 0)
	return result
}
