package main

import (
	"cory/fileReader"
	"fmt"
)

func main() {
	fmt.Println("Puzzle for Day 2")

	var smallTest string = "Day2/inputs/sample_data.txt"
	result := fileReader.ReadFileContents(smallTest)

	fmt.Print(result)
}
