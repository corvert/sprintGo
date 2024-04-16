package sprint

func StrConcatWith(strs []string, sep string) string {
	result := ""

	for _, v := range strs{
		result += v+sep
	}

	return result
}