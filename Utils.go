package Utils

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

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
