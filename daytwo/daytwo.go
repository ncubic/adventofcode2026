package daytwo

import (
	"advent2026/reg"
	"advent2026/util"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type DayTwo struct {
}

func init() {
	reg.Register(2, func() reg.Day {
		return DayTwo{}
	})
}

func precomputeDistances() map[string]map[string]int {
	pattern := []string{"r", "o", "y", "g", "b", "v"}
	distances := make(map[string]map[string]int)
	for indL, l := range pattern {
		distances[l] = make(map[string]int)
		for indK, k := range pattern {
			if k == l {
				distances[l][k] = 6
			} else if indK > indL {
				distances[l][k] = indK - indL
			} else {
				distances[l][k] = len(pattern) - indL + indK
			}
		}
	}

	for kl, vl := range distances {
		for kk, vk := range vl {
			fmt.Printf("Distance between %s and %s is %d\n", kl, kk, vk)
		}
	}

	return distances
}

func getPriorities(distances map[string]map[string]int) map[string][]string {
	priorities := make(map[string][]string)
	for k, v := range distances {
		priorities[k] = make([]string, 6, 6)
		for l, d := range v {
			priorities[k][d-1] = l
		}
	}

	for k, v := range priorities {
		fmt.Printf("For %s: ", k)
		for _, l := range v {
			fmt.Printf(" %s ", l)
		}
		fmt.Printf("\n")
	}

	return priorities
}

func (d DayTwo) Run(path string, part int) string {
	fmt.Printf("Starting day 2, part %d, path %s\n", part, path)
	distances := precomputeDistances()

	program, err := os.ReadFile(path)
	util.Check(err)

	if part == 1 {
		return RunPartOne(distances, program)
	} else {
		return RunPartTwo(distances, program)
	}
}

func RunPartOne(distances map[string]map[string]int, program []byte) string {
	traveled := 0
	b := "r"
	for i := 0; i < len(program); i++ {
		e := string(program[i])
		traveled += distances[b][e]
		b = e
	}

	return strconv.Itoa(traveled)
}

func RunPartTwo(distances map[string]map[string]int, program []byte) string {
	priorities := getPriorities(distances)
	progStr := string(program)

	b := "r"
	traveled := 0
	for {
		if len(program) == 0 {
			break
		}

		prios := priorities[b]
		ind := -1
		e := ""
		for j := 5; j >= 0; j-- {
			p := prios[j]
			ind = strings.Index(progStr, p)
			if ind >= 0 {
				e = p
				break
			}
		}

		if e == "" {
			break
		}

		progStr = strings.Replace(progStr, e, "", 1)
		traveled += distances[b][e]
		b = e
	}

	return strconv.Itoa(traveled)
}
