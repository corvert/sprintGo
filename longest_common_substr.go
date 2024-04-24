package sprint

import "fmt"

func LongestCommonSubstr(str1, str2 string) string {
	m := len(str1)
	n := len(str2)

	result := 0

	end := 0

	len := make([][]int, m+1)
	for i := range len{
		len[i] = make([]int, n+1)
	}
	

	currRow := 0

	for i := 0; i <= m; i++ {
		for j := 0; j <= n; j++ {
			if i == 0 || j == 0 {
				len[currRow][j] = 0
			} else if i > 0 && j > 0 && str1[i-1] == str2[j-1] {
				len[currRow][j] = len[1-currRow][j-1] + 1
				if len[currRow][j] > result {
					result = len[currRow][j]
					end = i - 1
				}

			} else {
				len[currRow][j] = 0
			}

		}
		currRow = 1 - currRow

	}
	if result == 0 {
		return "-1"
	}
	
	return str1[end-result+1 : result]

}
