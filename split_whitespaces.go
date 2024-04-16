package sprint


func SplitWhitespaces(s string) []string {
	result := []string{}

	res :=""

	for _, v := range s {
		
		res = res + string(v)
		
	
		if v == ' '|| v=='\n' || v == '\t'{
			res = res[:len(res)-1]
			result =append(result, res)
			res=""
		}
	}
	if res != ""{
		result = append(result, res)
	}

	return result

}
