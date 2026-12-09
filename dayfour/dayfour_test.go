package dayfour

import "testing"

func TestMatchesRGB(t *testing.T) {
	prefix := []rune("rgb")
	remains := []rune("rgbrgbr")

	result := matches(prefix, remains)
	if !result {
		t.Error("Not matches")
	}
}

func TestCountInstructionsOV(t *testing.T) {
	line := "o??v???y"

	ch := make(chan int)
	go countInstructions(ch, line)

	result := <-ch

	if result != 5 {
		t.Errorf("Invalid result received %d", result)
	}
}
