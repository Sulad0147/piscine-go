package student

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int
	placeQueen(0, &board)
}

func placeQueen(col int, board *[8]int) {
	if col == 8 {
		printSolution(*board)
		return
	}
	row := 1
	for row <= 8 {
		if isSafe(col, row, *board) {
			board[col] = row
			placeQueen(col+1, board)
		}
		row++
	}
}

func isSafe(col, row int, board [8]int) bool {
	i := 0
	for i < col {
		if board[i] == row || board[i]-i == row-col || board[i]+i == row+col {
			return false
		}
		i++
	}
	return true
}

func printSolution(board [8]int) {
	i := 0
	for i < 8 {
		z01.PrintRune(rune(board[i] + 48)) // 48 = '0'
		i++
	}
	z01.PrintRune('\n')
}
