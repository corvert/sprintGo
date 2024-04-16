package sprint


func SplitWhitespaces(s string) []string {
	result := []string{}

	res :=""

	for _, v := range s {
		
		res = res + string(v)
		
	
		if v == ' '{
			res = res[:len(res)-1]
			result =append(result, res)
			res=""
		}
	}

	return result

}
