package sprint

import "fmt"

func BalancedParentheses(input string) bool {
	//result := []rune(input)

	count1 := 0 //{
	count2 := 0 // }
	count3 := 0 //[
	count4 := 0 //]
	count5 := 0 // (
	count6 := 0 //)

	for _, i := range input {
		if i == '{'{
			count1++
			
		}else if i == '}'{
			count2++
			
		}else if i == '['{
			count3++
			
		}else if i == ']'{
			count4++
			
		}else if i=='('{
			count5++
			
		}else if i == ')'{
			count6++
			
		}
		
	}
	if count1 == count2 && count3 == count4 && count5 == count6{
		return true
	}
return false
}
