package main

import (
	_ "advent2026/dayone"
	_ "advent2026/daytwo"
	_ "advent2026/daythree"
	_ "advent2026/dayfour"
	"advent2026/reg"
	"flag"
	"fmt"
)

func Check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	day := flag.Int("day", 1, "Which day to run")
	path := flag.String("path", "dayone//example", "Which data set from day to run")
	part := flag.Int("part", 1, "Which part of the puzzle to run")
	flag.Parse()

	fmt.Printf("Day %d, path %s, part %d\n", *day, *path, *part)
	dayFunc, ok := reg.Registry[*day]
	if !ok {
		panic("Day handler not found")
	}

	dayHandler := dayFunc()
	answer := dayHandler.Run(*path, *part)
	fmt.Printf("Answer for part %d is %s", *part, answer)
}
