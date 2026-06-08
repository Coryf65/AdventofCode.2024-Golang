package Utils

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// turns on more verbose logging for debugging purposes
var isDebug bool = true

func ReadFileContentsToString(path string) string {
	var result string

	content, err := os.Open(path)

	if err != nil {
		log.Fatal(err)
	}

	defer content.Close()

	scanner := bufio.NewScanner(content)
	scanner.Split(bufio.ScanLines)

	// handle each line read
	for scanner.Scan() {
		result += scanner.Text() + "\n"
	}

	// handle scanner errors
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return result
}

// Reads file contents into a string array
func ReadFileContentsToArray(path string) []string {
	var result []string

	content, err := os.Open(path)

	if err != nil {
		log.Fatal(err)
	}

	defer content.Close()

	scanner := bufio.NewScanner(content)
	//scanner.Split(bufio.ScanLines)

	// handle each line read
	for scanner.Scan() {
		result = append(result, scanner.Text())
	}

	// handle scanner errors
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return result
}

// Reads the file contents into a int array
func ReadFileContentsToIntArray(path string) []int {
	var result []int

	content, err := os.Open(path)

	if err != nil {
		log.Fatal(err)
	}

	defer content.Close()

	scanner := bufio.NewScanner(content)
	//scanner.Split(bufio.ScanLines)

	// handle each line read
	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(fmt.Errorf("failed to convert string to int: %w", err))
		}
		result = append(result, num)
	}

	// handle scanner errors
	if err := scanner.Err(); err != nil {
		panic(fmt.Errorf("failed to scan file: %w", err))
	}

	return result
}

// reads the contents of a file and returns an array of arrays of strings, where each inner array represents a line in the file split by spaces
// based on an example online: https://stackoverflow.com/questions/8757389/reading-a-file-into-a-two-dimensional-array-in-go
func ReadFileContentsToArrayArray(path string) [][]string {
	file, err := os.Open(path)
	if err != nil {
		panic(fmt.Errorf("failed to open file: %w", err))
	}

	defer file.Close()

	result := make([][]string, 0, 1000)

	sc := bufio.NewScanner(file)
	for sc.Scan() {
		t := sc.Text()
		spl := strings.Split(t, " ")

		report := make([]string, len(spl))

		for i := 0; i < len(spl); i++ {
			l := spl[i]
			report[i] = l
		}

		result = append(result, report)
	}

	if sc.Err() != nil {
		panic(fmt.Errorf("failed to scan reports: %w", sc.Err()))
	}

	return result
}

// Read file contents into a 2D array of ints, where each inner array represents a line in the file split by spaces and converted to ints
func ReadFileContentsToIntArrayArray(path string) [][]int {
	file, err := os.Open(path)
	if err != nil {
		panic(fmt.Errorf("failed to open file: %w", err))
	}

	defer file.Close()

	result := make([][]int, 0, 1000)

	sc := bufio.NewScanner(file)
	for sc.Scan() {
		t := sc.Text()
		spl := strings.Split(t, " ")

		report := make([]int, len(spl))

		for i := 0; i < len(spl); i++ {
			l := spl[i]
			num, err := strconv.Atoi(l)
			if err != nil {
				panic(fmt.Errorf("failed to convert string to int: %w", err))
			}
			report[i] = num
		}

		result = append(result, report)
	}

	if sc.Err() != nil {
		panic(fmt.Errorf("failed to scan reports: %w", sc.Err()))
	}

	return result
}

// just a test
func Diff(a int, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

// prints the answer in a nice format
func PrintAnswer(answer string) {
	fmt.Print("\n\n")
	fmt.Print("************************\n")
	fmt.Println("Answer: ", answer)
	fmt.Print("************************\n")
}

// converts the text provided into an array of ints, and returns that new []int
func ConvertToIntArray(text string) []int {

	// 1. Split the string by the comma delimiter into a string slice
	strSlice := strings.Split(text, ",")

	// 2. Pre-allocate an int slice with the exact required capacity
	intSlice := make([]int, 0, len(strSlice))

	// 3. Loop through the strings and convert each to an int
	for _, s := range strSlice {
		// Trim any accidental whitespace around the numbers
		trimmed := strings.TrimSpace(s)

		num, err := strconv.Atoi(trimmed)
		if err != nil {
			fmt.Printf("Error converting %q: %v\n", s, err)
			continue
		}
		intSlice = append(intSlice, num)
	}

	// Output the resulting int slice
	if isDebug {
		fmt.Printf("Type: %T, Value: %v\n", intSlice, intSlice)
	}

	return intSlice
}

// split the string by the separator, then return
// (before = the text before the separator, after = the text after the separator, isFound = whether the separator was found)
// example: (47|53) -> before = 47, after = 53, isFound = true
func SplitString(s string, separator string) (int, int, bool) {
	before, after, isFound := strings.Cut(s, separator)
	if isDebug {
		fmt.Printf("Cut(%q, %q) = %q, %q, %v\n", s, separator, before, after, isFound)
	}
	beforeInt, _ := strconv.Atoi(before)
	afterInt, _ := strconv.Atoi(after)
	return beforeInt, afterInt, isFound
}
