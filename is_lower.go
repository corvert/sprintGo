package sprint

func IsLower(s string) bool {

	for _, charNumber := range s {
        if charNumber > 'z' || charNumber < 'a' {
            return false
        }
    }
    return true 

}