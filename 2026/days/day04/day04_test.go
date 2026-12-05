package day04

import "testing"

func TestMinInstructions(t *testing.T) {
	input := "?rv"
	output := MinInstructions(input)
	expected := 2
	if output != expected {
		t.Errorf("TestMinInstructions failed, got %d, expected %d", output, expected)
	}
}

func TestPartOneA(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

	output := PartOne(input)
	expected := "16"

	if output != expected {
		t.Errorf("TestPartOneA failed, got %q, expexted %q", output, expected)
	}
}

func TestPartTwoA(t *testing.T) {
	input := "?rv"
	output := PartTwo(input)
	expected := "2"

	if output != expected {
		t.Errorf("TestPartTwoA failed, got %q, expexted %q", output, expected)
	}
}

func TestPartTwoB(t *testing.T) {
	input := `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`
	output := PartTwo(input)
	expected := "16"

	if output != expected {
		t.Errorf("TestPartTwoB failed, got %q, expexted %q", output, expected)
	}
}
