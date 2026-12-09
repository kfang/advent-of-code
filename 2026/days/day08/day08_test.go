package day08

import "testing"

func TestPartOne(t *testing.T) {
	output := PartOne(`Seed: abcde
Password start: 60
Password length: 8`)
	expected := "dceacbed"

	if output != expected {
		t.Errorf("TestPartOne failed, got %q, expected %q", output, expected)
	}
}

func TestPartTwo(t *testing.T) {
	output := PartTwo(`Seed: abcde
Password start: 60
Password length: 8`)
	//expected := "edebcaac"
	expected := "dceacbed"

	if output != expected {
		t.Errorf("TestPartTwo failed, got %q, expected %q", output, expected)
	}
}
