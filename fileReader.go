package fileReader

import (
	"bufio"
	"log"
	"os"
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
	scanner.Split(bufio.ScanLines)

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
