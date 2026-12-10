package daytempl

import (
	"strconv"

	"advent2026/reg"
)

type DayTempl struct{}

func init() {
	reg.Register(-1, func() reg.Day {
		return DayTempl{}
	})
}

func (d DayTempl) Run(path string, part int) string {
	answer := 0

	return strconv.Itoa(answer)
}
