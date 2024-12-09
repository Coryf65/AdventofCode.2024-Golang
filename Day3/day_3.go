package main

import (
	"cory/Utils"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("-- Puzzle for Day 3 --")

	//var testInput string = ";(,)<mul(595,110)~ #(select()-?who():mul(732,729)+/;%@mul(924,700) }&when()}why()mul(633,308)$~;what()&do()*/;[mul(262,908))&mul(389,398);do()){who()@mul(149,778),when()] where()what()@mul(613,679)mul(265,766)![%$what()mul(630,508)-!<don't()'mul(147,924)where()<select()who()(<%mul(474,738)!;%/ ,where()don't()@^mul(30,245){$from(){]when()mul(654,901)~what()<select()how():mul(448,606) how()mul(224,308)what()(?]mul(65,32)^]*$!?+select()mul(955,7))+mul(210,861)+@<mul(740,438)mul(739,458)from(),mul(707,293):~mul(190,804)-^!, %who()}mul(683,718)[)):"
	var puzzleFile string = "/mnt/sda1/Code/_AdventofCode/AdventofCode.2024-Golang/Day3/inputs/puzzle_data.txt"
	fileData := Utils.ReadFileContentsToString(puzzleFile)

	answer := PartOne(fileData)

	Utils.PrintAnswer(strconv.Itoa(answer))
}

func PartOne(input string) int {
	return ParsePattern(input)
}

func ParsePattern(uh string) int {
	var total int = 0
	myPattern, _ := regexp.Compile("mul\\(\\d*,\\d*\\)")
	fmt.Printf("uh: %v \n pattern: %v", uh, myPattern)

	matches := myPattern.FindAllString(uh, -1)

	fmt.Println("\n", matches)

	for _, v := range matches {
		cleaned := strings.ReplaceAll(v, "mul(", "")
		cleaned = strings.ReplaceAll(cleaned, ")", "")
		spliter := strings.SplitN(cleaned, ",", 2)
		num1, _ := strconv.Atoi(spliter[0])
		num2, _ := strconv.Atoi(spliter[1])
		fmt.Println(num1, num2)
		mul := Multiply(num1, num2)
		fmt.Println("mul: ", mul)

		total += mul
		fmt.Println("total: ", total)
	}

	return total
}

func Multiply(a int, b int) int {
	return a * b
}
