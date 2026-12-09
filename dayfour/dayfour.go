package dayfour

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"

	"advent2026/reg"
	"advent2026/util"
)

type DayFour struct{}

var wildcard = '?'

func init() {
	reg.Register(4, func() reg.Day {
		return DayFour{}
	})
}

func matches(prefix []rune, remains []rune) bool {
	pi := 0
	cprefix := slices.Clone(prefix)
	for i := 0; i < len(remains); i++ {
		if pi >= len(cprefix) {
			pi = 0
		}

		pc := cprefix[pi]
		rc := remains[i]

		if pc == wildcard || rc == wildcard || pc == rc {
			if pc == wildcard {
				cprefix[pi] = rc
			}
			pi++
			continue
		}
		return false
	}
	return true
}

func countInstructions(ch chan int, line string) {
	r := []rune(line)

	requiredChars := make([]rune, 0, len(line))
	for _, c := range r {
		if !slices.Contains(requiredChars, c) && c != wildcard {
			requiredChars = append(requiredChars, c)
		}
	}

	var winner []rune = nil
	for b := 1; b <= len(line); b++ {
		prefix := r[:b]
		remains := r[b:]

		if matches(prefix, remains) {
			winner = prefix
			break
		}
	}

	if winner != nil {
		fmt.Printf("Answer for %s is %s\n", line, string(winner))
		ch <- len(winner)
	} else {
		ch <- len(line)
	}
}

func (d DayFour) Run(path string, part int) string {
	file, err := os.Open(path)
	util.Check(err)
	defer file.Close()

	ch := make(chan int)
	workers := 0

	scanner := bufio.NewScanner(file)
	bline := ""
	for scanner.Scan() {
		line := scanner.Text()
		if part != 2 {
			go countInstructions(ch, line)
			workers++
		} else {
			bline += line
		}
	}

	if part == 2 {
		go countInstructions(ch, bline)
		workers++
	}

	answer := 0
	for workers > 0 {
		answer += <-ch
		workers--
	}

	return strconv.Itoa(answer)
}
