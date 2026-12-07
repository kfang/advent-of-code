package day06

import "testing"

func TestPartOne(t *testing.T) {
	output := PartOne(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`)

	expected := "6"
	if output != expected {
		t.Errorf("TestPartOne failed. got %q, expected %q}", output, expected)
	}
}

func TestPartTwo(t *testing.T) {
	output := PartTwo(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`)

	expected := "12,22"
	if output != expected {
		t.Errorf("TestPartOne failed. got %q, expected %q}", output, expected)
	}
}
