package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func ReadFileContents(path string) ([]int, []int) {
	var left []int
	var right []int
	var fileData string

	content, err := os.Open(path)

	if err != nil {
		log.Fatal(err)
	}

	defer content.Close()

	scanner := bufio.NewScanner(content)
	scanner.Split(bufio.ScanLines)

	// handle each line read
	for scanner.Scan() {
		fileData = scanner.Text()
		cory := strings.Fields(fileData)

		leftNum, err := strconv.Atoi(cory[0])
		rightNum, err := strconv.Atoi(cory[1])

		if err != nil {
			fmt.Println("Error:", err)
		}

		left = append(left, leftNum)
		right = append(right, rightNum)
	}

	// handle scanner errors
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return left, right
}

func main() {
	fmt.Println("Puzzle for Day 1")

	var leftNumbers []int
	var rightNumbers []int
	var distance []int

	leftNumbers, rightNumbers = ReadFileContents("Day 1/inputs/day_1_input.txt")

	// read in a list
	// fmt.Print("\n\n")
	// fmt.Printf("leftNumbers: \n%v\n", leftNumbers)
	// fmt.Printf("rightNumbers: \n%v\n", rightNumbers)

	// put in order smallest to largest 2 lists left and right
	slices.Sort(leftNumbers)
	slices.Sort(rightNumbers)

	fmt.Print("\n\n")
	fmt.Printf("sorted leftNumbers: \n%v\n", leftNumbers)
	fmt.Printf("sorted rightNumbers: \n%v\n", rightNumbers)

	// now pair each number and calculate the distance between them
	distance = DistanceBetween(leftNumbers, rightNumbers)

	// now get the sum of them all together
	answer := AddAll(distance)

	if answer <= 0 {
		answer = answer - answer - answer
	}

	fmt.Print("\n\n")
	fmt.Print("************************\n")
	fmt.Println("Answer: ", answer)
	fmt.Print("************************\n")
}

func DistanceBetween(leftNumbers []int, rightNumbers []int) []int {
	var result []int

	for i := 0; i < len(leftNumbers); i++ {
		// at each index count distance between
		// pair smallest number in the left list and smallest in the right list, should be 2
		left := leftNumbers[i]
		right := rightNumbers[i]

		if left > right {
			result = append(result, left-right)
		} else {
			result = append(result, right-left)
		}
	}

	return result
}

func AddAll(distance []int) int {
	var result int = 0

	// could switch to a map, better performance
	for i := 0; i < len(distance); i++ {
		result += distance[i]
	}

	// small test = 11
	return result
}
