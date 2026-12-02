package dayone

import (
	"advent2026/reg"
	"advent2026/util"
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func printArray(a []string) {
	for _, v := range a {
		fmt.Printf("%s\n", v)
	}
}

type DayOne struct {
}

func init() {
	reg.Register(1, func() reg.Day {
		return DayOne{}
	})
}

func (d DayOne) Run(path string, part int) string {
	file, err := os.Open(path)
	util.Check(err)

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
	if part == 2 {
		max = 0
	}

	for range 3 {
		if len(records[max]) == 0 {
			if part == 2 {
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

	return strconv.Itoa(answer)
}
