package main

import (
	"cory/Utils"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var isDebug bool = true

type Rules struct {
	thisNumber int
	after      []int
}

func main() {
	fmt.Println("-- Puzzle for Day 5 --")

	var rules string = "/mnt/sdb1/Code/_AdventofCode/AdventofCode.2024-Golang/Day5/inputs/sample_rules.txt"
	rulesData := Utils.ReadFileContentsToArray(rules)

	//var updates string = "/mnt/sdb1/Code/_AdventofCode/AdventofCode.2024-Golang/Day5/inputs/sample_update.txt"
	//updatesPart := Utils.ReadFileContentsToArray(updates)

	//var actual_answer int = 143
	var actual_answer int = 61

	rulesPart := RulesDataToRules(rulesData)
	//answer := PartOne(updatesPart, rulesPart) need to parse the update into an array of int arrays first
	answer := PartOne([][]int{}, rulesPart)

	if actual_answer == answer {
		fmt.Println("\nCORRECT!!!!!")
	} else {
		fmt.Printf("found %d", answer)
		fmt.Printf("\nwrong.... should have found %d total", actual_answer)
	}

	Utils.PrintAnswer(strconv.Itoa(answer))
}

func PartOne(updates [][]int, rulesInput []Rules) int {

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
		fmt.Printf("checking update %d\n", update)
		// setChecked := ValidateSet(update, rulesInput)
		// middle_value := GetMiddleNumberFromSet(setChecked)
		// result += middle_value
	}

	return result
}

// validates if the set is in the correct order based on the rules, return the set if correct, otherwise return an empty array
func ValidateSet(setToCheck []int, rules []Rules) []int {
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
						if isDebug {
							fmt.Printf("number %d should be before number %d\n", currentNumber, after_number)
						}
						// not in the correct order
						return []int{}
					}
				}
				my_order = append(my_order, currentNumber)
			}
		}
	}

	if !slices.Equal(my_order, setToCheck) {
		fmt.Printf("the order is not correct, found %v\n", my_order)
		return []int{}
	} else {
		fmt.Printf("the order is correct, %v\n", my_order)
		return setToCheck
	}
}

// get the middle number of the set and return it as the answer
func GetMiddleNumberFromSet(setToCheck []int) int {
	// get the middle number from the input array
	middle_number := setToCheck[len(setToCheck)/2]
	if isDebug {
		fmt.Printf("the middle number is %d\n", middle_number)
	}
	return middle_number
}

// converts the rules raw data into a list of rules structs
func RulesDataToRules(rulesData []string) []Rules {
	result := []Rules{}

	for i := 0; i < len(rulesData); i++ {

		thisNumber, after, _ := SplitString(rulesData[i], "|")

		report := Rules{
			thisNumber: thisNumber,
			after:      []int{after},
		}
		result = append(result, report)
	}
	return result
}

// split the string by the separator, then return
// (before = the text before the separator, after = the text after the separator, isFound = whether the separator was found)
func SplitString(s string, separator string) (int, int, bool) {
	before, after, isFound := strings.Cut(s, separator)
	if isDebug {
		fmt.Printf("Cut(%q, %q) = %q, %q, %v\n", s, separator, before, after, isFound)
	}
	beforeInt, _ := strconv.Atoi(before)
	afterInt, _ := strconv.Atoi(after)
	return beforeInt, afterInt, isFound
}
