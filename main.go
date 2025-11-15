package main

import (
	"fmt"
)

type Game interface {
	Build()
	Move()
	Check()
	Display()
}

type TicTacToe struct {
	board      [3][3]string
	validMoves [][2]int
}

func (t *TicTacToe) Build() {
	t.board = [3][3]string{
		{"▪", "▪", "▪"},
		{"▪", "▪", "▪"},
		{"▪", "▪", "▪"},
	}

	t.validMoves = [][2]int{
		{0, 0}, {0, 1}, {0, 2},
		{1, 0}, {1, 1}, {1, 2},
		{2, 0}, {2, 1}, {2, 2},
	}
}

func (t *TicTacToe) Move(row, col int, player string) bool {
	if t.board[row][col] == "▪" {
		t.board[row][col] = player
		t.removeValidMove(row, col)
		return true
	}
	return false
}

func (t *TicTacToe) removeValidMove(row, col int) {
	for i, move := range t.validMoves {
		if move[0] == row && move[1] == col {
			t.validMoves = append(t.validMoves[:i], t.validMoves[i+1:]...)
		}
	}
}

// Check for a win or draw.
func (t TicTacToe) Check() bool {
	// Check rows and columns for a win
	for i := 0; i < 3; i++ {
		if (t.board[i][0] != "▪" && t.board[i][0] == t.board[i][1] && t.board[i][1] == t.board[i][2]) ||
			(t.board[0][i] != "▪" && t.board[0][i] == t.board[1][i] && t.board[1][i] == t.board[2][i]) {
			return true // Win found
		}
	}

	// Check diagonals
	if (t.board[0][0] != "▪" && t.board[0][0] == t.board[1][1] && t.board[1][1] == t.board[2][2]) ||
		(t.board[0][2] != "▪" && t.board[0][2] == t.board[1][1] && t.board[1][1] == t.board[2][0]) {
		return true // Win found
	}

	return false // No win
}

func (t TicTacToe) Display() {
	for _, row := range t.board {
		fmt.Println(row)
	}
}

func main() {
	game := TicTacToe{}
	game.Build()
	currentPlayer := "X"

	for { // while there are still valid moves, continue game
		game.Display()

		if len(game.validMoves) == 0 {
			fmt.Println("Draw!")
			break
		}

		var row, col int
		fmt.Printf("Player %s, enter your move (row and column)\n", currentPlayer)

		// Read input and check for errors
		_, err := fmt.Scanf("%d %d", &row, &col)
		if err != nil {
			fmt.Println("Invalid input, please enter numbers.")
			continue
		}

		// Validate input
		if row < 0 || row > 2 || col < 0 || col > 2 {
			fmt.Println("Invalid move. Please enter row and column numbers between 0 and 2.")
			continue
		}

		if game.Move(row, col, currentPlayer) {
			if game.Check() {
				game.Display()
				fmt.Printf("Player %s wins!\n", currentPlayer)
				break
			}
			if currentPlayer == "X" {
				currentPlayer = "O"
			} else {
				currentPlayer = "X"
			}
		} else {
			fmt.Println("Invalid move, try again.")
		}
	}
}

