package main

import (
	"testing"
)

// Test checkIfWinner with horizontal winning combinations
func TestCheckIfWinner_HorizontalTopRow(t *testing.T) {
	playerSelections := []int{1, 2, 3}
	result := checkIfWinner(playerSelections)
	if !result {
		t.Error("Expected true for winning combination [1, 2, 3]")
	}
}

func TestCheckIfWinner_HorizontalMiddleRow(t *testing.T) {
	playerSelections := []int{4, 5, 6}
	result := checkIfWinner(playerSelections)
	if !result {
		t.Error("Expected true for winning combination [4, 5, 6]")
	}
}

func TestCheckIfWinner_HorizontalBottomRow(t *testing.T) {
	playerSelections := []int{7, 8, 9}
	result := checkIfWinner(playerSelections)
	if !result {
		t.Error("Expected true for winning combination [7, 8, 9]")
	}
}

// Test checkIfWinner with vertical winning combinations
func TestCheckIfWinner_VerticalLeftColumn(t *testing.T) {
	playerSelections := []int{1, 4, 7}
	result := checkIfWinner(playerSelections)
	if !result {
		t.Error("Expected true for winning combination [1, 4, 7]")
	}
}

func TestCheckIfWinner_VerticalMiddleColumn(t *testing.T) {
	playerSelections := []int{2, 5, 8}
	result := checkIfWinner(playerSelections)
	if !result {
		t.Error("Expected true for winning combination [2, 5, 8]")
	}
}

// Test checkIfWinner with diagonal winning combinations
func TestCheckIfWinner_DiagonalTopLeftToBottomRight(t *testing.T) {
	playerSelections := []int{1, 5, 9}
	result := checkIfWinner(playerSelections)
	if !result {
		t.Error("Expected true for winning combination [1, 5, 9]")
	}
}

func TestCheckIfWinner_DiagonalTopRightToBottomLeft(t *testing.T) {
	playerSelections := []int{3, 5, 7}
	result := checkIfWinner(playerSelections)
	if !result {
		t.Error("Expected true for winning combination [3, 5, 7]")
	}
}

// Test checkIfWinner with non-winning combinations
func TestCheckIfWinner_NoWinningCombination(t *testing.T) {
	playerSelections := []int{1, 2, 4}
	result := checkIfWinner(playerSelections)
	if result {
		t.Error("Expected false for non-winning combination [1, 2, 4]")
	}
}

func TestCheckIfWinner_EmptySelections(t *testing.T) {
	playerSelections := []int{}
	result := checkIfWinner(playerSelections)
	if result {
		t.Error("Expected false for empty selections")
	}
}

// Test checkIfWinner with mixed selections containing a winning combination
func TestCheckIfWinner_MixedSelectionsWithWin(t *testing.T) {
	// Player has positions 1, 2, 3, 5, 8 - should still win with top row
	playerSelections := []int{1, 5, 2, 8, 3}
	result := checkIfWinner(playerSelections)
	if !result {
		t.Error("Expected true when winning combination exists among other selections")
	}
}
