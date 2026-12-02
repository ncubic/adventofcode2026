package reg

type Day interface {
	Run(path string, part int) string
}

var Registry = map[int]func() Day{}

func Register(day int, dayFunc func() Day) {
	Registry[day] = dayFunc
}
