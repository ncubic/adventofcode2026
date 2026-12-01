package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func printArray(a []string) {
	for _, v := range a {
		fmt.Printf("%s\n", v)
	}
}

func main() {
	path := flag.String("path", "", "Path to file")
	leastCommon := flag.Bool("least", false, "Least common search")
	flag.Parse()

	file, err := os.Open(*path)
	check(err)

	records := make([]map[string]int, 0, 1000)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		setInd := -1
		for ind, values := range records {
			_, ok := values[line]
			if ok {
				setInd = ind
				delete(values, line)
				break
			}
		}

		if len(records) <= setInd+1 {
			records = append(records, make(map[string]int))
		}

		records[setInd+1][line] = 1
	}

	results := make([]string, 0, 3)
	max := len(records) - 1
	if *leastCommon {
		max = 0
	}

	for range 3 {
		if len(records[max]) == 0 {
			if *leastCommon {
				max += 1
			} else {
				max -= 1
			}
		}

		if max < 0 {
			break
		}

		for k, _ := range records[max] {
			delete(records[max], k)
			results = append(results, k)
			break
		}

	}

	printArray(results)
	answer := 1
	for _, num := range results {
		numInt, _ := strconv.Atoi(num)
		answer *= numInt
	}

	fmt.Printf("Answer is %d", answer)

}
