package sprint




func ArrAny(f func(string) bool, a []string) bool {

	for _, v :=range a{
		if f(v){
			return true
		}
	}
	return false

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