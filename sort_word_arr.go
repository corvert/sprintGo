package sprint

func SortWordArr(a []string) []string {
	//result := []string{}

for i := 0; i < len(a); i++ {
	for j := 0; j < len(a)-i-1; j++ {
		if a[j] > a[j+1]{
			a[j], a[j+1]= a[j+1], a[j]
		}
		
	}
	
}



	return a

}