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

// Great example found online
func ReadFileContentsToArrayArray(path string) [][]int {
	f, err := os.Open(path)
	if err != nil {
		panic(fmt.Errorf("failed to open file: %w", err))
	}

	defer f.Close()

	reports := make([][]int, 0, 1000)

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		t := sc.Text()
		spl := strings.Split(t, " ")

		report := make([]int, len(spl))

		for i := 0; i < len(spl); i++ {
			l, err := strconv.ParseInt(spl[i], 10, 8)
			if err != nil {
				panic(fmt.Errorf("failed to parse level in report: %w", err))
			}

			report[i] = int(l)
		}

		reports = append(reports, report)
	}

	if sc.Err() != nil {
		panic(fmt.Errorf("failed to scan reports: %w", err))
	}

	return reports
}

func Diff(a int, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

func PrintAnswer(answer string) {
	fmt.Print("\n\n")
	fmt.Print("************************\n")
	fmt.Println("Answer: ", answer)
	fmt.Print("************************\n")
}
