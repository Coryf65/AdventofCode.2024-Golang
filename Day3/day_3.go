package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	fmt.Println("-- Puzzle for Day 3 --")

	//var filePath string = "/mnt/sda1/Code/_AdventofCode/AdventofCode.2024-Golang/Day3/inputs/puzzle_data.txt"
	//var smallTest string = "Day2/inputs/sample_data.txt"
	//testData := Utils.ReadFileContentsToArrayArray(filePath)

	// have the text file seperated by (line + \n)
	PartOne()
}

func PartOne() {
	//var num int = 012

	//fmt.Print(unicode.IsOneOf())
	fmt.Println(strings.ReplaceAll("gfg gfg gfg", "g", ""))

	var testInput string = ";(,)<mul(595,110)~ #(select()-?who():mul(732,729)+/;%@mul(924,700) }&when()}why()mul(633,308)$~;what()&do()*/;[mul(262,908))&mul(389,398);do()){who()@mul(149,778),when()] where()what()@mul(613,679)mul(265,766)![%$what()mul(630,508)-!<don't()'mul(147,924)where()<select()who()(<%mul(474,738)!;%/ ,where()don't()@^mul(30,245){$from(){]when()mul(654,901)~what()<select()how():mul(448,606) how()mul(224,308)what()(?]mul(65,32)^]*$!?+select()mul(955,7))+mul(210,861)+@<mul(740,438)mul(739,458)from(),mul(707,293):~mul(190,804)-^!, %who()}mul(683,718)[)):"

	Test(testInput)

}

func Test(uh string) {
	var myPattern string = "([mul(]\\d*,\\d*\\))"
	fmt.Printf("uh: %v \n pattern: %v", uh, myPattern)

	matched, err := regexp.MatchString(myPattern, uh)

	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n ", matched)

}

func Multiply(a int, b int) int {
	return a * b
}
