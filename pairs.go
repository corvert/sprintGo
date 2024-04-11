package sprint

import (
	"fmt"
)

func Pairs() string {

	result := ""

	for i := 0; i <= 99; i++ {
		for j := i+1; j <= 99; j++ {
			if len(result) > 0 {
				result += ", "
			}
			result += fmt.Sprintf("%02d %02d", i, j)
		}
	}
	return result

}
