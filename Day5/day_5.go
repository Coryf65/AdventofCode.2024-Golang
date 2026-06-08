package main

import (
	"cory/Utils"
	"fmt"
	"slices"
	"strconv"
)

var isDebug bool = true

type Rules struct {
	thisNumber int
	after      []int
}

func main() {
	fmt.Println("-- Puzzle for Day 5 --")

	var rules string = "/mnt/sdb1/Code/_AdventofCode/AdventofCode.2024-Golang/Day5/inputs/sample_rules.txt"
	rulesData := Utils.ReadFileContentsToArrayArray(rules)

	var updates string = "/mnt/sdb1/Code/_AdventofCode/AdventofCode.2024-Golang/Day5/inputs/sample_update.txt"
	updatesData := Utils.ReadFileContentsToArrayArray(updates)

	//var actual_answer int = 143
	var actual_answer int = 61

	fmt.Println(rulesData)
	fmt.Println(updatesData)

	rulesPart := RulesDataToRules(rulesData)

	var updatesPart [][]int
	// loop for each update and convert it to an [][]int
	for i := 0; i < len(updatesData); i++ {
		for j := 0; j < len(updatesData[i]); j++ {
			updatesPart = append(updatesPart, Utils.ConvertToIntArray(updatesData[i][j]))
		}
	}

	answer := PartOne(updatesPart, rulesPart) // need to parse the update into an array of int arrays first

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

	// loop through each update set
	for _, update := range updates {
		fmt.Printf("checking update %d\n", update)
		setChecked := ValidateSet(update, rulesInput)
		middle_value := GetMiddleNumberFromSet(setChecked)
		result += middle_value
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

			// TODO: if the current number does not have any rules, add it to the numbers_noRules array
			if !slices.Contains(rules., currentNumber) {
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
func RulesDataToRules(rulesData [][]string) []Rules {
	result := []Rules{}

	// use map to store and prevent dupes
	rulesMap := make(map[int][]int)

	for i := 0; i < len(rulesData); i++ {
		for j := 0; j < len(rulesData[i]); j++ {
			thisNumber, after, _ := Utils.SplitString(rulesData[i][j], "|")

			// check if the current number exists in the map
			if afterList, exists := rulesMap[thisNumber]; exists {
				// if it exists, add the after number to the existing list
				rulesMap[thisNumber] = append(afterList, after)
			} else {
				// if it does not exist, create a new entry in the map
				rulesMap[thisNumber] = []int{after}
			}
		}

	}

	//TODO: works okay, need to now check all of one number and place all after numbers into the same struct distinctly
	for thisNumber, afterList := range rulesMap {
		report := Rules{
			thisNumber: thisNumber,
			after:      afterList,
		}
		result = append(result, report)
	}

	return result
}
