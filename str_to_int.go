package sprint

import "strconv"

func StrToInt(s string) int {

	str, err := strconv.Atoi(s)
	if err != nil{
		return 0 
	}else {
		return str
	}

}