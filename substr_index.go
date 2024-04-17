package sprint



func SubstrIndex(s string, toFind string) int {

	if toFind>s{
		return -1
	}

for i:=0; i < len(s); i++{
	if s[i:i+len(toFind)] == toFind{

		return i
	}
}


	return -1

}