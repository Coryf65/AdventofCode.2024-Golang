package main

import (
	"cory/Utils"
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("-- Puzzle for Day 4 --")

	// example index array
	// 0  1  2  3  4
	// 5  6  7  8  9
	// 10 11 12 13 14
	// 15 16 17 18 19
	// 20 21 22 23 24

	// [0 1 2 3] Horizontal
	// [0 5 10 15] Vertical
	// [0 6 12 18] NorthWest to SouthEast diagonal
	// [0 4 8 12] NorthEast to SouthWest Diagonal

	var puzzleFile string = "/mnt/sda1/Code/_AdventofCode/AdventofCode.2024-Golang/Day4/inputs/sample2_data.txt"
	fileData := Utils.ReadFileContentsToString(puzzleFile)

	var actual_answer int = 18
	answer := PartOne(fileData)

	if actual_answer == answer {
		fmt.Println("CORRECT!!!!!")
	}

	Utils.PrintAnswer(strconv.Itoa(answer))
}

func PartOne(input string) int {

	// find this word in the puzzle
	word := "XMAS"
	occurences := 0

	// words can be horizontal, vertical, diagonal, written backwards, or even overlapping other words.

	// read into an array
	// maybe start with the easy part of just finding the word in the horizontal direction, then add the vertical and diagonal directions after that
	for i := 0; i < len(input); i++ {
		// reads left to right, exactly 4 chars
		

		// then checks if this is matching our word
		// if so increment counter
		if "" == word {
			occurences += 1
		}

	}

	// need to do looping with offsets to match the conditions

	if word == "XMAS" {
		fmt.Println("yo")
	}

	return occurences
}
