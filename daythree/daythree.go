package daythree

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"advent2026/reg"
	"advent2026/util"
)

type DayThree struct{}

type Point struct {
	x int
	y int
}

type Line struct {
	p1 Point
	p2 Point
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

	ch <- count
}

func countRotatedSquares(i int, j int, m [][]int8, ch chan int) {
	count := 0

	if i == len(m)-1 {
		ch <- 0
		return
	}

	p1 := Point{i, j}
	for r := i + 1; r < len(m); r++ {
		row := m[r]
		for c := j + 1; c < len(row); c++ {
			if c == j || row[c] == 0 {
				continue
			}

			p2 := Point{r, c}
			line := calculate(p1, p2, c, j)

			if isValid(line.p1, m) && isValid(line.p2, m) {
				count++
			}
		}
	}

	ch <- count
}

func calculate(p1 Point, p2 Point, c int, j int) Line {
	if c > j {
		return calculateCounterClockwise(p1, p2)
	} else {
		return calculateClockwise(p1, p2)
	}
}

func calculateClockwise(p1 Point, p2 Point) Line {
	dx := p2.x - p1.x
	dy := p2.y - p1.y

	return Line{
		p1: Point{
			x: p2.x - dy,
			y: p2.y + dx,
		},
		p2: Point{
			x: p1.x - dy,
			y: p1.y + dx,
		},
	}
}

func calculateCounterClockwise(p1 Point, p2 Point) Line {
	dx := p2.x - p1.x
	dy := p2.y - p1.y

	return Line{
		p1: Point{
			x: p2.x + dy,
			y: p2.y - dx,
		},
		p2: Point{
			x: p1.x + dy,
			y: p1.y - dx,
		},
	}
}

func isValid(p Point, m [][]int8) bool {
	x := p.x
	y := p.y

	if x < 0 || x >= len(m) {
		return false
	}

	row := m[x]
	if y < 0 || y >= len(row) {
		return false
	}

	if m[x][y] == 0 {
		return false
	}

	return true
}

func (d DayThree) Run(path string, part int) string {
	fmt.Printf("Starting day 3, part %d, path %s\n", part, path)

	m := buildMatrix(path)
	ch := make(chan int)
	count := 0

	for i, row := range m {
		for j := range row {
			if m[i][j] == 0 || j == len(row)-1 {
				continue
			}

			l := len(row) - j - 1
			go countSquares(i, j, l, m, ch)
			count++

			if part == 2 {
				go countRotatedSquares(i, j, m, ch)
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
