package dayfive

import "testing"

func TestParse(t *testing.T) {
	commands := ParseCommands("./example")
	if len(commands) != 6 {
		t.Errorf("Invalid number of commands: %d", len(commands))
	}

	expected := []Command{
		{op: Append, value: "9"},
		{op: Multiply, value: "9"},
		{op: Divide, value: "2"},
		{op: Replace, value: "19"},
		{op: Octal},
		{op: Backspace},
	}

	for i := 0; i < len(commands); i++ {
		c := commands[i]
		e := expected[i]

		if c.op != e.op || c.value != e.value {
			t.Errorf("Mismatch between op %d and %d, or value %s and %s", c.op, e.op, c.value, e.value)
		}
	}
}

func TestPermutate(t *testing.T) {
	perms := Permutate(3, 6)
	if len(perms) != 216 {
		t.Errorf("Invalid number of permutations: %d", len(perms))
	}
	expectedf := []int{0, 0, 0}
	expecteds := []int{0, 0, 1}
	expectedsl := []int{5, 5, 4}
	expectedl := []int{5, 5, 5}

	if expectedf[0] != perms[0][0] {
		t.Errorf("Invalid first check %v", perms[0])
	}
	if expecteds[2] != perms[1][2] {
		t.Errorf("Invalid second check %v", perms[1])
	}
	if expectedsl[2] != perms[214][2] {
		t.Errorf("Invalid semi last check %v", perms[214])
	}
	if expectedl[1] != perms[215][1] {
		t.Errorf("Invalid last check %v", perms[215])
	}
}
