package day02

import (
	"testing"
)

// Fill in the sample input and expected answers from the Day 1 puzzle
// statement (the Advent of Code page lists a sample next to each part).
// Once PartOne/PartTwo are implemented, these tests pin the answers down.

func TestPartOne(t *testing.T) {
	input := "obbvb"
	expected := "16"
	if output := PartOne(input); output != expected {
		t.Errorf("PartOne(%q) = %q, want %q", input, output, expected)
	}

	input = "roygbv"
	expected = "11"
	if output := PartOne(input); output != expected {
		t.Errorf("PartOne(%q) = %q, want %q", input, output, expected)
	}

	input = "vbgyor"
	expected = "30"
	if output := PartOne(input); output != expected {
		t.Errorf("PartOne(%q) = %q, want %q", input, output, expected)
	}

	input = "vvvvvv"
	expected = "35"
	if output := PartOne(input); output != expected {
		t.Errorf("PartOne(%q) = %q, want %q", input, output, expected)
	}
}

func TestPartTwo(t *testing.T) {
	input := "rybryb"
	expected := "32"
	if output := PartTwo(input); output != expected {
		t.Errorf("PartTwo(%q) = %q, want %q", input, output, expected)
	}

	input = "vrvbvg"
	expected = "33"
	if output := PartTwo(input); output != expected {
		t.Errorf("PartTwo(%q) = %q, want %q", input, output, expected)
	}

	input = "groovyyoyo"
	expected = "55"
	if output := PartTwo(input); output != expected {
		t.Errorf("PartTwo(%q) = %q, want %q", input, output, expected)
	}

	input = "roygbvroygbvroygbv"
	expected = "103"
	if output := PartTwo(input); output != expected {
		t.Errorf("PartTwo(%q) = %q, want %q", input, output, expected)
	}
}
