package main

import (
	"cory/Utils"
	"fmt"
)

func main() {
	fmt.Println("-- Puzzle for Day 2 --")

	var smallTest string = "/mnt/sda1/Code/_AdventofCode/AdventofCode.2024-Golang/Day2/inputs/puzzle_data.txt"
	//var smallTest string = "Day2/inputs/sample_data.txt"
	result := Utils.ReadFileContentsToIntArrayArray(smallTest)

	// have the text file seperated by (line + \n)
	PartOne(result)
}

func PartOne(data [][]int) {

	var totalSafeReports int = 0
	var previous int = 0
	var previousIndex int = 0
	var originalDirection string = ""
	var direction string = ""
	var numDiff int = 0

	fmt.Print(data)
	fmt.Print("\n\n")

	fmt.Println("data length :", len(data))
	fmt.Print("\n")

	// or i could loop until i hit a new line? then save stuff and move on?
	for i, report := range data {
		// each report
		fmt.Printf("data[%v]: %v", i, data[i])
		fmt.Print("\n\n")

		// each element in report
		for j, element := range report {

			fmt.Println(len(report))

			if j == 0 {
				// skip first to compare next
				continue
			}

			if j > 0 {
				previousIndex = j - 1
				previous = report[previousIndex]
				originalDirection = direction
			}

			fmt.Println("previous: ", previous)
			fmt.Println("current:  ", element)
			numDiff = Utils.Diff(element, previous)

			if element == previous {
				direction = "="
				fmt.Println(direction, Utils.Diff(element, previous))
				// bad report
				fmt.Println("BAD")
				break
			}

			// bad report
			if numDiff < 0 || numDiff > 3 {
				fmt.Println("BAD")
				break
			}

			if element < previous {
				direction = "<"
				fmt.Println(direction, Utils.Diff(element, previous))
			}

			if element > previous {
				direction = ">"
				fmt.Println(direction, Utils.Diff(element, previous))
			}

			// >= 1, <= 3 diffs

			if j != 1 && !NotSameDirection(originalDirection, direction) {
				fmt.Println("BAD")
				break
			}

			if len(report) == j+1 {
				totalSafeReports += 1
				fmt.Println("\n👍")
			}
		}
	}

	fmt.Printf("Total safe Reports: %v\n\n", totalSafeReports)
}

func NotSameDirection(previousDirection, currentDirection string) bool {
	if currentDirection != previousDirection {
		//return false
		fmt.Printf("\n- current: '%v' and previous: '%v' NOT SAME DIRECTION \n\n", currentDirection, previousDirection)
		return false
	}
	return true
}
