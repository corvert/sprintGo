package sprint

func NbrBase(n int, base string) string {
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