package sprint

import "fmt"

func StrCompress(input string) string {

	output := ""
	count := 1

	if input == ""{
		return output
	}

	for i := 1; i < len(input); i++ {

		if input[i] == input[i-1] {
			count++

		} else {
			if count > 1{
			output += fmt.Sprintf("%v%c", count, input[i-1])
			} else{
				output += fmt.Sprintf("%c", input[i-1])
			}
			count = 1
		}
	}
	if count > 1{
		output += fmt.Sprintf("%v%c",count, input[len(input)-1])
		
	}else{
		output += fmt.Sprintf("%c", input[len(input)-1])
	
}

	return output
}
