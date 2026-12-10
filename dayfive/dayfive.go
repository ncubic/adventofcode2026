package dayfive

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"regexp"
	"strconv"
	"strings"

	"advent2026/reg"
	"advent2026/util"
)

type DayFive struct{}

type Operation int

const (
	Append Operation = iota
	Multiply
	Divide
	Replace
	Octal
	Backspace
)

type Command struct {
	op    Operation
	value string
}

func init() {
	reg.Register(5, func() reg.Day {
		return DayFive{}
	})
}

func ParseCommands(path string) []Command {
	file, err := os.ReadFile(path)
	util.Check(err)

	commands := make([]Command, 0)
	line := string(file)
	re := regexp.MustCompile("\\[([0-9A-Za-z\\-/>\\*]+)\\]")
	for _, m := range re.FindAllStringSubmatch(line, -1) {
		exp := m[1]
		c := Command{}

		switch {
		case len(exp) == 1:
			c = Command{Append, exp}
		case string(exp[0]) == "*":
			c = Command{Multiply, string(exp[1])}
		case string(exp[0]) == "/":
			c = Command{Divide, string(exp[1])}
		case strings.Contains(exp, "->"):
			c = Command{Replace, string(exp[0]) + string(exp[3])}
		case exp == "oct":
			c = Command{Octal, ""}
		case exp == "bksp":
			c = Command{Backspace, ""}
		}
		commands = append(commands, c)
	}

	return commands
}

func calcCombos(l int, n int) int {
	sum := 1
	for range l {
		sum *= n
	}
	return sum
}

func Permutate(limit int, count int) [][]int {
	n := calcCombos(limit, count)

	combos := make([][]int, n)
	for i := range combos {
		inBase := strconv.FormatInt(int64(i), count)
		sInBase, _ := strconv.Atoi(inBase)
		r := fmt.Sprintf("%03d", sInBase)

		first, _ := strconv.Atoi(string(r[0]))
		second, _ := strconv.Atoi(string(r[1]))
		third, _ := strconv.Atoi(string(r[2]))
		combos[i] = []int{first, second, third}
	}

	return combos
}

func exec(c Command, current int) int {
	switch c.op {
	case Append:
		str := strconv.Itoa(current) + c.value
		num, _ := strconv.Atoi(str)
		return num
	case Multiply:
		num, _ := strconv.Atoi(c.value)
		return current * num
	case Divide:
		num, _ := strconv.Atoi(c.value)
		div := float64(current) / float64(num)
		return int(math.Floor(div))
	case Replace:
		str := strconv.Itoa(current)
		str = strings.ReplaceAll(str, string(c.value[0]), string(c.value[1]))
		num, _ := strconv.Atoi(str)
		return num
	case Octal:
		str := strconv.FormatInt(int64(current), 8)
		num, _ := strconv.Atoi(str)
		return num
	case Backspace:
		str := strconv.Itoa(current)
		sstr := str[:len(str)-1]
		num, _ := strconv.Atoi(sstr)
		return num
	}
	return 0
}

func execAll(cInd []int, current int, commands []Command) int {
	answer := current
	for _, ind := range cInd {
		c := commands[ind]
		answer = exec(c, answer)
	}
	if answer > 0 {
		fmt.Printf("Answer is %d for %v\n", answer, cInd)
	}
	return answer
}

func (d DayFive) Run(path string, part int) string {
	if part == 1 {
		return RunPartOne(path)
	}
	return RunPartTwo(path)
}

func RunPartOne(path string) string {
	answers := make(map[int]bool)
	commands := ParseCommands(path)

	for i := range 3 {
		perms := Permutate(i+1, len(commands))
		for _, cInds := range perms {
			answer := execAll(cInds, 0, commands)
			if !answers[answer] {
				answers[answer] = true
			}
		}
	}

	answer := 0
	for ans := range answers {
		answer += ans
	}

	return strconv.Itoa(answer)
}

func explore(ch chan map[int]bool, commands []Command) {
	found := make(map[int]bool)
	current := 0
	for limit := 100; limit >= 0; limit-- {
		r := rand.IntN(len(commands))
		c := commands[r]
		candidate := exec(c, current)
		if candidate < 10_000 {
			current = candidate
		}
		if !found[current] {
			limit = 100
			found[current] = true
		}
	}

	ch <- found
}

func RunPartTwo(path string) string {
	commands := ParseCommands(path)

	agentCount := 10_000

	ch := make(chan map[int]bool)
	for i := agentCount; i > 0; i-- {
		go explore(ch, commands)
	}

	answer := 0
	allUnique := make(map[int]bool)
	for range agentCount {
		res := <-ch
		for k := range res {
			if !allUnique[k] {
				answer += k
				allUnique[k] = true
			}
		}
	}

	return strconv.Itoa(answer)
}
