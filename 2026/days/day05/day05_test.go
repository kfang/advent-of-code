package day05

import "testing"

func TestPartOne(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	output := PartOne(input)
	expected := "4268"

	if output != expected {
		t.Errorf("TestPartOne failed. got %q, expected %q", output, expected)
	}
}

func TestPartTwo(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	output := PartTwo(input)
	expected := "35332647"

	if output != expected {
		t.Errorf("TestPartTwo failed. got %q, expected %q", output, expected)
	}
}
