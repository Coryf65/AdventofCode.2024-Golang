package main

import (
	"cory/Utils"
	"fmt"
)

func main() {
	fmt.Println("-- Puzzle for Day 2 --")

	var smallTest string = "/mnt/sda1/Code/_AdventofCode/AdventofCode.2024-Golang/Day2/inputs/one_line.txt"
	//var smallTest string = "Day2/inputs/sample_data.txt"
	result := Utils.ReadFileContentsToArrayArray(smallTest)

	// have the text file seperated by (line + \n)
	PartOne(result)
}

func PartOne(data [][]int8) {

	var previous int8 = 0
	var previousIndex int = 0
	var originalDirection string = ""
	var direction string = ""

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

			if j == 0 {
				// skip first to compare next
				continue
			}

			if j > 0 {
				previousIndex = j - 1
				previous = report[previousIndex]
			}

			fmt.Println("previous: ", previous)
			fmt.Println("current: ", element)

			if element == previous {
				direction = "="
				fmt.Println(direction, diff(element, previous))
			}

			if element < previous {
				direction = "<"
				fmt.Println(direction, diff(element, previous))
			}

			if element > previous {
				direction = ">"
				fmt.Println(direction, diff(element, previous))
			}

			if direction != originalDirection {
				//return false
				fmt.Println("\n - NOT SAME DIRECTION")
			}

		}
	}
}

func diff(a int8, b int8) int8 {
	if a < b {
		return b - a
	}
	return a - b
}
