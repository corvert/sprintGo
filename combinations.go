package sprint

import "fmt"

func Combinations() string {

	result := ""

	for i := 0; i <= 9; i++ {
		for j := i+1; j <= 9; j++ {
			for k := j+1; k <= 9; k++ {
				if len(result) > 0 {
					result += ", "
				}
		
				result += fmt.Sprintf("%d%d%d", i, j, k)
				
			}
			
		}
		
		
	}

	return result

}