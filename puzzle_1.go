package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func Cory() {
	var left []string
	fmt.Println("uninit:", left)
	content, err := os.Open("inputs/puzzle_1_small_test.txt")

	if err != nil {
		log.Fatal(err)
	}

	defer content.Close()

	fmt.Println(content)
	scanner := bufio.NewScanner(content)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		fmt.Println(scanner.Text())
		// save into new arrays?
		// odd into left
		// even into right

	}

	// handle scanner errors
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

func main() {
	fmt.Println("Hello, World!")
	Cory()

	// read in a list

	// put in order smallest to largest 2 lists lef and right

}

// location ID,

// pair smallest number in the left list and smallest in the right list
// then 2nd smallest from left to same on right
