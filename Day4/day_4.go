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

	var puzzleFile string = "/mnt/sdb1/Code/_AdventofCode/AdventofCode.2024-Golang/Day4/inputs/day_4_input.txt"
	fileData := Utils.ReadFileContentsToArrayArray(puzzleFile)

	var actual_answer int = 18
	answer := PartOne(fileData)

	if actual_answer == answer {
		fmt.Println("\nCORRECT!!!!!")
	} else {
		fmt.Printf("found %d", answer)
		fmt.Printf("\nwrong.... should have found %d total", actual_answer)
	}

	Utils.PrintAnswer(strconv.Itoa(answer))

	// // Example 3x3 grid
	// grid := [][]int{
	// 	{1, 2, 3},
	// 	{4, 5, 6},
	// 	{7, 8, 9},
	// }

	// Traverse from the center element (5)
	//traverse8Directions(grid, 1, 1)
}

func PartOne(input [][]string) int {
	word := []rune("XMAS")
	occurrences := 0

	grid := make([][]rune, 0, len(input))
	for _, row := range input {
		if len(row) == 0 {
			continue
		}
		grid = append(grid, []rune(row[0]))
	}

	if len(grid) == 0 {
		return 0
	}

	rows := len(grid)
	cols := len(grid[0])

	directions := [][2]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}

	inBounds := func(r int, c int) bool {
		return r >= 0 && r < rows && c >= 0 && c < cols
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] != word[0] {
				continue
			}

			for _, direction := range directions {
				dr, dc := direction[0], direction[1]
				matches := true

				for i := 1; i < len(word); i++ {
					nr := r + dr*i
					nc := c + dc*i

					if !inBounds(nr, nc) || grid[nr][nc] != word[i] {
						matches = false
						break
					}
				}

				if matches {
					occurrences++
				}
			}
		}
	}

	return occurrences
}
