package main

import (
	"fmt"
	"os"
	"strconv"

	"aoc/day01"
	"aoc/day02"
	"aoc/internal/input"
)

type part func(lines []string) (int, error)

var days = map[int][2]part{
	1: {day01.Part1, day01.Part2},
	2: {day02.Part1, day02.Part2},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <day> [input file]")
		os.Exit(1)
	}
	
	day, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("day must be a number")
		os.Exit(1)
	}
	parts, ok := days[day]
	if !ok {
		fmt.Printf("day %d is not registered in main.go\n", day)
		os.Exit(1)
	}

	path := input.Path(day)
	if len(os.Args) > 2 {
		path = os.Args[2]
	}
	lines, err := input.Lines(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	for i, solve := range parts {
		ans, err := solve(lines)
		if err != nil {
			fmt.Printf("part %d: %v\n", i+1, err)
			continue
		}
		fmt.Printf("part %d: %d\n", i+1, ans)
	}
}
