package main

import (
	"cory/Utils"
	"fmt"
	"slices"
	"strconv"
)

type Rules struct {
	thisNumber int
	after      []int
}

func main() {
	fmt.Println("-- Puzzle for Day 5 --")

	var rules string = "/mnt/sdb1/Code/_AdventofCode/AdventofCode.2024-Golang/Day5/inputs/sample_rules.txt"
	rulesPart := Utils.ReadFileContentsToIntArray(rules)

	var updates string = "/mnt/sdb1/Code/_AdventofCode/AdventofCode.2024-Golang/Day5/inputs/sample_update.txt"
	updatesPart := Utils.ReadFileContentsToIntArray(updates)

	//var actual_answer int = 143
	var actual_answer int = 61

	answer := PartOne(updatesPart, rulesPart)

	if actual_answer == answer {
		fmt.Println("\nCORRECT!!!!!")
	} else {
		fmt.Printf("found %d", answer)
		fmt.Printf("\nwrong.... should have found %d total", actual_answer)
	}

	Utils.PrintAnswer(strconv.Itoa(answer))
}

func PartOne(updates []int, rulesInput []int) int {

	result := 0

	// sample_list_1 := []int{75, 47, 61, 53, 29}
	// correct_order_1 := []int{75, 47, 61, 53, 29}

	// example_1 := []Rules{
	// 	{thisNumber: 75, after: []int{29, 53, 47, 61, 13}},
	// 	{thisNumber: 47, after: []int{53, 13, 61, 29}},
	// 	{thisNumber: 61, after: []int{13, 53, 29}},
	// 	{thisNumber: 53, after: []int{29, 13}},
	// 	{thisNumber: 29, after: []int{13}},
	// }

	// loop through each update set
	for _, update := range updates {
		middle_value := GetMiddleNumberFromSet(updates, rules)
		result += middle_value
	}

	return result
}

func GetMiddleNumberFromSet(setToCheck []int, rules []Rules) int {
	my_order := []int{}

	for i := 0; i < len(setToCheck); i++ {
		currentNumber := setToCheck[i]
		for _, rule := range rules {
			if rule.thisNumber == currentNumber {
				for _, after_number := range rule.after {
					// check to make sure current number is before the after_number
					after_index := slices.Index(setToCheck, after_number)
					current_index := slices.Index(setToCheck, currentNumber)

					if after_index == -1 || current_index == -1 {
						// this number does not exist then skip
						continue
					}

					if current_index > after_index {
						fmt.Printf("number %d should be before number %d\n", currentNumber, after_number)
						// not in the correct order
						return 0
					}
				}
				my_order = append(my_order, currentNumber)
			}
		}
	}

	if !slices.Equal(my_order, setToCheck) {
		fmt.Printf("the order is not correct, found %v\n", my_order)
		return 0
	} else {
		fmt.Printf("the order is correct, %v\n", my_order)
		// todo: get the middle number of the correct order and return it as the answer

		// get the middle number from the input array
		middle_number := setToCheck[len(setToCheck)/2]
		fmt.Printf("the middle number is %d\n", middle_number)
		return middle_number
	}
}
