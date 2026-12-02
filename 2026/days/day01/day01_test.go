package day01

import (
	"log"
	"os"
	"testing"
)

// Fill in the sample input and expected answers from the Day 1 puzzle
// statement (the Advent of Code page lists a sample next to each part).
// Once PartOne/PartTwo are implemented, these tests pin the answers down.

func TestPartOne(t *testing.T) {
	data, err := os.ReadFile("sample.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := string(data)
	expected := "186276"
	if output := PartOne(input); output != expected {
		t.Errorf("PartOne(%q) = %q, want %q", input, output, expected)
	}
}

func TestPartTwo(t *testing.T) {
	data, err := os.ReadFile("sample.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := string(data)
	expected := "193050"
	if output := PartTwo(input); output != expected {
		t.Errorf("PartOne(%q) = %q, want %q", input, output, expected)
	}
}
