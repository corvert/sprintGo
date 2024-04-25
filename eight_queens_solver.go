package sprint

import (
	"strconv"
)

func EightQueensSolver() string {
	result := ""

	board := make([][]bool, 8)
	for i := 0; i < 8; i++ {
		board[i] = make([]bool, 8)

	}
	outputs := [][]int{}
	solve8Queens(board, 0, &outputs)

	for _, output := range outputs {
		result += formatSol(output)
	}
	result = result[:len(result)-1]
	return  result
}

func formatSol(output []int) string {
	result := ""
	for _, row := range output {
		result += strconv.Itoa(row)
	}
	result += "\n"
	return result
}

func solve8Queens(board [][]bool, row int, outputs *[][]int) {
	if row == 8 {
		output := []int{}
		for i := 0; i < 8; i++ {
			for j := 0; j < 8; j++ {
				if board[i][j] {
					output = append(output, j+1)
					break
				}

			}

		}
		*outputs = append(*outputs, output)
		return
	}

	for col := 0; col < 8; col++ {
		if isSafe(board, row, col) {

			board[row][col] = true
			solve8Queens(board, row+1, outputs)
			board[row][col] = false
		}

	}

}

func isSafe(board [][]bool, row, col int) bool {
	for i := 0; i < row; i++ {
		if board[i][col] {
			return false
		}

	}
	for i, j := row-1, col-1; i >= 0 && j >= 0; i, j = i-1, j-1 {
		if board[i][j] {
			return false
		}

	}
	for i, j := row-1, col+1; i >= 0 && j < 8; i, j = i-1, j+1 {
		if board[i][j] {
			return false
		}
	}
	return true
}
