package daythree

import (
	"advent2026/reg"
	"advent2026/util"
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type DayThree struct {
}

func init() {
	reg.Register(3, func() reg.Day {
		return DayThree{}
	})
}

func buildMatrix(path string) [][]int8 {
	file, err := os.Open(path)
	util.Check(err)
	defer file.Close()

	m := make([][]int8, 0, 0)
	scanner := bufio.NewScanner(file)
	i := 0
	for scanner.Scan() {
		line := scanner.Text()
		m = append(m, make([]int8, 0, len(line)))
		for _, char := range line {
			isHash := int8(0)
			if char == '#' {
				isHash = int8(1)
			}
			m[i] = append(m[i], isHash)
		}
		i++
	}

	for _, row := range m {
		for _, val := range row {
			fmt.Printf(" %d ", val)
		}
		fmt.Printf("\n")
	}

	return m
}

func countSquares(i int, j int, l int, m [][]int8, ch chan int) {
	count := 0

	for c := 1; c <= l; c++ {
		fmt.Printf(" c %d  l %d  \n", c, l)
		if m[i][j+c] == 0 {
			continue
		}
		if len(m) <= (i+c) || m[i+c][j] == 0 {
			continue
		}
		if m[i+c][j+c] == 0 {
			continue
		}
		count += 1
	}

	fmt.Printf("For i=%d j=%d count=%d\n", i, j, count)

	ch <- count

}

func countRotatedSquares(i int, j int, m [][]int8, ch chan int) {
	count := 0

	for r := 1; c <= l; c++ {
		fmt.Printf(" c %d  l %d  \n", c, l)
		if m[i][j+c] == 0 {
			continue
		}
		if len(m) <= (i+c) || m[i+c][j] == 0 {
			continue
		}
		if m[i+c][j+c] == 0 {
			continue
		}
		count += 1
	}

	fmt.Printf("For i=%d j=%d count=%d\n", i, j, count)

	ch <- count

}

func (d DayThree) Run(path string, part int) string {
	fmt.Printf("Starting day 3, part %d, path %s\n", part, path)

	m := buildMatrix(path)
	ch := make(chan int)
	count := 0

	for i, row := range m {
		for j, _ := range row {
			if m[i][j] == 0 || j == len(row)-1 {
				continue
			}

			l := len(row) - j - 1
			go countSquares(i, j, l, m, ch)
			count++

			if part == 2 {
				go countRotatedSquares(i, j, l, m, ch)
				count++
			}
		}
	}

	num := 0
	for j := 0; j < count; j++ {
		num += <-ch
	}

	return strconv.Itoa(num)
}
