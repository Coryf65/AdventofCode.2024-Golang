package main

import (
	"cory/fileReader"
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Puzzle for Day 2")

	var smallTest string = "Day2/inputs/sample_data.txt"
	result := fileReader.ReadFileContents(smallTest)

	// have the text file seperated by (line + \n)
	fmt.Print(result)
	fmt.Print("\n\n")
	// now need to look at each number and know the up or down
	// also by how much difference is it

	// could use slices to go one by one? up to the length on the line?
	Cory(result)
}

func Cory(data string) {

	cleaned := strings.ReplaceAll(data, " ", "")
	myslice := cleaned[0:2]

	fmt.Println(myslice)

	// or i could looop until i hit a new line? then save stuff and move on?
	for i := 0; i < len(cleaned); i++ {
		fmt.Println("i: ", myslice[i])
	}
}
