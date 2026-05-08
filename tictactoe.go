package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// --- Global Variables---

// TTT board
var board []string = []string{"-", "-", "-", "-", "-", "-", "-", "-", "-"}

// Player marks
var player string = "X"
var computer string = "O"

// Player Position
type Position struct {
	X []int
	O []int
}

var playerPos Position = Position{}

// List winning combinations
var winners [][]int = [][]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // Rows
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // Columns
	{0, 4, 8}, {2, 4, 6}, // Diagonals
}

// --- Helper Functions---

// Print the board
func printBoard(brd []string) {
	fmt.Printf(
		` %v | %v | %v 
-----------
 %v | %v | %v 
-----------
 %v | %v | %v
`, brd[0], brd[1], brd[2], brd[3], brd[4], brd[5], brd[6], brd[7], brd[8])
	// Print a newline to keep the next statement clean
	fmt.Printf("\n")
}

// Validate a choice
func validateChoice(choice int) bool {
	if choice > 8 || choice < 0 {
		// check of choice is within bounds of the board
		return false
	}
	if board[choice] != "-" {
		// check if the coordinate is occupied
		return false
	}
	return true
}

// Find Block algo for computer

func findBlockMove(playerMark string) (int, bool) {
	for _, combo := range winners {
		pCount := 0
		emptyIndex := -1

		for _, pos := range combo {
			if board[pos] == playerMark {
				pCount++
			} else if board[pos] == "-" {
				emptyIndex = pos
			}
		}

		// If the player has 2 in a row and the 3rd is empty, block it!
		if pCount == 2 && emptyIndex != -1 {
			return emptyIndex, true
		}
	}
	return -1, false
}

// Individual game round

func gameLoop() {
	// Define a single game round:
	// PLAYER TURN
	// get the players choice & immediately validate
	playerChoice := -1

	for !validateChoice(playerChoice) {
		fmt.Println("Select a coordinate between 0-8")
		fmt.Scanln(&playerChoice)
		// loop breaks if playerChoice is valid
		if !validateChoice(playerChoice) {
			fmt.Println("Invalid choice, choose again")

		}
	}
	// Add the player to  the board position
	board[playerChoice] = player
	// Append playerChoice to playerPos X
	playerPos.X = append(playerPos.X, playerChoice)
	// Print the board at the end of the turn
	printBoard(board)
	// Check for draw or win before computer turn

	// check for a win
	if checkWin(playerPos.X) {
		return
	}
	if checkWin(playerPos.O) {
		return
	}

	// check for a draw
	if checkDraw(playerPos.X, playerPos.O) {
		return
	}

	// COMPUTER TURN
	// get the computers choice
	fmt.Println("Computer is thinking...")
	// try to block the player
	blockMove, found := findBlockMove("X")

	var computerChoice int
	if found {
		computerChoice = blockMove
	} else {
		computerChoice = rand.IntN(9)
	}
	if !validateChoice(computerChoice) {
		fmt.Println("Invalid computer choice, choosing again...")
	}
	for !validateChoice(computerChoice) {
		computerChoice = rand.IntN(9)
		// loop breaks here if computerChoice is valid

	}
	// Add the computer to  the board position
	board[computerChoice] = computer
	// Append computerChoice to playerPos O
	playerPos.O = append(playerPos.O, computerChoice)
	// Print the board at the end of the turn
	printBoard(board)
}

// Check for winners
func checkWin(moves []int) bool {
	for _, combo := range winners {
		// Check if moves are in winners
		if slices.Contains(moves, combo[0]) && slices.Contains(moves, combo[1]) && slices.Contains(moves, combo[2]) {
			return true
		}
	}
	return false
}

// Check for draws
func checkDraw(movesX []int, movesO []int) bool {
	// If checkWin returns true, there can't be a draw
	if checkWin(movesX) || checkWin(movesO) {
		return false
	}
	// Check if all 9 spaces have been occupied
	unocc := 0
	for _, pos := range board {
		// tally unoccupied slots
		if pos == "-" {
			unocc++
		}
	}
	return unocc == 0
}

// --- Main function---
func ticTacToe() {
	fmt.Println("Welcome to ticTacToe!")
	printBoard(board)
	// test a single round
	// gameLoop()

	//Prompt user
	fmt.Println("Select 1 to start the game, select 0 to quit:")
	promptResp := 2
	fmt.Scanln(&promptResp)
	// game loop starts
	for promptResp == 1 {
		// Start a round
		gameLoop()
		// check for a win
		if checkWin(playerPos.X) {
			fmt.Println("Player won!!!")
			promptResp = 0
		}
		if checkWin(playerPos.O) {
			fmt.Println("Computer won!!!")
			promptResp = 0
		}

		// check for a draw
		if checkDraw(playerPos.X, playerPos.O) {
			fmt.Println("Draw! No one won. Play again? Yes(select 1) / No(select 0)")
			fmt.Scanln(&promptResp)
		}

	}
}
