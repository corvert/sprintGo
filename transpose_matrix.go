package sprint

func TransposeMatrix(matrix [][]int) [][]int {
	result := make([][]int, len(matrix[0]))

	for i, rows := range matrix{
		for j := range rows{
			result[j] = append(result[j], matrix[i][j])
		}
	}
return result
}