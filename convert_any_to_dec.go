package sprint

import (
	"math"
	"strings"
)

func ConvertAnyToDec(s string, base string) int {
	result := 0

	if len(base) < 2 || strings.ContainsAny(base, "+-") {
		return 0
	}



	counts := make(map[byte]int)

	for i:=0; i<len(base); i++{
		counts[base[i]] = i
	}

	for i:= len(s)-1; i >=0; i--{
		if value, ok := counts[s[i]]; ok{
			result += value * int(math.Pow(float64(len(base)), float64(len(s)-1-i)))
		}else{
			return 0
		}
	}


	return result
}