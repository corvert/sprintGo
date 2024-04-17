package sprint

import "fmt"

func SubstrIndex(s string, toFind string) int {

	if len(toFind)<=0{
		return 0
	}

	if len(toFind) > len(s) {
		return -1
	}


	for i := 0; i <= len(s); i++ {
		if s[i:i+len(toFind)] == toFind {
			fmt.Println(s[i:i+len(toFind)])
			return i
		}
	}

	return -1

}
