package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"unicode"
)

func main() {
	hasWinner := false
	var playerOneSelections = make([]int, 0, 5)
	var playerTwoSelections = make([]int, 0, 5)
	playerTurn := 1
	markedPositions := make(map[int]string)

	displayBoard(make(map[int]string))

	for {
		if playerTurn == 1 {
			selection := makeSelection(playerTurn, &playerOneSelections, markedPositions)
			markedPositions[selection] = "X"
			displayBoard(markedPositions)
			if len(playerOneSelections) >= 3 {
				hasWinner = checkIfWinner(playerOneSelections)
				if hasWinner {
					fmt.Println("Player 1 is the winner!")
				}
			}
			playerTurn = 2
		} else {
			selection := makeSelection(playerTurn, &playerTwoSelections, markedPositions)
			markedPositions[selection] = "O"
			displayBoard(markedPositions)
			if len(playerTwoSelections) >= 3 {
				hasWinner = checkIfWinner(playerTwoSelections)
				if hasWinner {
					fmt.Println("Player 2 is the winner!")
				}
			}
			playerTurn = 1
		}
		if hasWinner {
			break
		}
		if len(playerOneSelections)+len(playerTwoSelections) == 9 && !hasWinner {
			fmt.Println("Game has finished in draw.")
			break
		}
	}
}

func makeSelection(playerTurn int, playerSelections *[]int, markedPositions map[int]string) int {
	fmt.Printf("Player %v to act: type 1 to 9: ", playerTurn)

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	selection := scanner.Text()

	if !unicode.IsNumber([]rune(selection)[0]) {
		fmt.Println("Invalid input. Enter a number between 1 and 9.")
		return makeSelection(playerTurn, playerSelections, markedPositions)
	}

	parsedSelection, _ := strconv.Atoi(selection)

	if parsedSelection < 1 || parsedSelection > 9 {
		fmt.Println("Selection should be between 1 and 9")
		return makeSelection(playerTurn, playerSelections, markedPositions)
	}

	if _, ok := markedPositions[parsedSelection]; ok {
		fmt.Println("This position is already marked.")
		return makeSelection(playerTurn, playerSelections, markedPositions)
	}

	*playerSelections = append(*playerSelections, parsedSelection)
	return parsedSelection
}

func displayBoard(markedPositions map[int]string) {
	getValue := func(pos int) string {
		if val, exists := markedPositions[pos]; exists {
			return val
		}
		return " "
	}

	fmt.Println("   |   |   ")
	fmt.Printf(" %s | %s | %s \n",
		getValue(1),
		getValue(2),
		getValue(3))
	fmt.Println("___|___|___")
	fmt.Println("   |   |   ")
	fmt.Printf(" %s | %s | %s \n",
		getValue(4),
		getValue(5),
		getValue(6))
	fmt.Println("___|___|___")
	fmt.Println("   |   |   ")
	fmt.Printf(" %s | %s | %s \n",
		getValue(7),
		getValue(8),
		getValue(9))
	fmt.Println("   |   |   ")
}

func checkIfWinner(playerSelections []int) bool {
	winningCombinations := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
		{1, 4, 7},
		{2, 5, 8},
		{3, 6, 9},
		{1, 5, 9},
		{3, 5, 7},
	}

	for _, combination := range winningCombinations {
		count := 0
		for _, pos := range combination {
			if slices.Contains(playerSelections, pos) {
				count++
			}
		}
		if count == 3 {
			return true
		}
	}
	return false
}
