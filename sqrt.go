package sprint

func Sqrt(n int) int {

	if n == 1{
		return 1
	}

	


	if n>0{
		res := 1
		sqrt := 0
		for i := 1; i <= n; i++ {
			res = i *i
			sqrt++
			if res == n{
				return sqrt
			}
			
		}
		return 0
	}else{
		return 0
	}

}
