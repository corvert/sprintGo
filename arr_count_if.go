package sprint






func ArrCountIf(f func(string) bool, tab []string) int {
	count := 0

	for _, v :=range tab{
		if f(v){
			if true{
				count++
			}
		}
	}
	return count

}

func IsUpper(s string) bool {

	for _, charNumber := range s {
        if charNumber > 'Z' || charNumber < 'A' {
            return false
        }
    }
    return true 
}

func IsAlphanumeric(s string) bool {


	for _, v := range s{
		if v>='A' && v<='Z' ||  v>='a' && v<='z' ||  v>='0' && v<='9'{
			return true
		}else{
			return false
		}
	}
	return false

}

func IsLower(s string) bool {

	for _, charNumber := range s {
        if charNumber > 'z' || charNumber < 'a' {
            return false
        }
    }
    return true 

}

func IsNumeric(s string) bool {

	for _, number := range s {
		if number < '0' || number > '9' {
			return false
		}

	}
	return true

}
