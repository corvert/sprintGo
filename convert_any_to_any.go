package sprint

import (
	"math"
	"strings"
)

func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {

	var answer int
	answer=convertAnyToDec(nbr, baseFrom)
	result:=nbrBase(answer, baseTo)

	return result

}



func nbrBase(n int, base string) string {
	isNeg := false

	if len(base) < 2{
		return "NV"
	}

	if base == ""{
		return "NV"
	}
	
	counts := make(map[rune]int)
	for _, char := range base{
		if counts[char] == 1||  char == '+' || char == '-'{
			return "NV"
		}
		counts[char]++
	}

	if len(counts) < 2{
		return "NV"
	}

	result := ""

	if n<0{
		isNeg = true
		n = -n
	}



for n>0{
	reminder := n % len(base)
		result = string(base[reminder]) + result
		n = n/len(base)
	}

	if isNeg {
		result = "-"+result
	}

	return result

}



func convertAnyToDec(s string, base string) int {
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