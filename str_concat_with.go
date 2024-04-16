package sprint

func StrConcatWith(strs []string, sep string) string {
	result := ""

	for _, v := range strs{
		result += v+sep
	}

	result= result[:len(result)-1]

	return result
}