package day03

import (
	"strings"
	"testing"
)

func TestPartOneA(t *testing.T) {
	input := strings.TrimSpace(
		`#...#
.....
.....
.....
#...#`)

	output := PartOne(input)
	expected := "1"

	if output != expected {
		t.Errorf("PartOneA got %q, want %q", output, expected)
	}
}

func TestPartOneB(t *testing.T) {
	input := strings.TrimSpace(
		`.#..#
.....
.....
.#..#
.....`)

	output := PartOne(input)
	expected := "1"

	if output != expected {
		t.Errorf("PartOneB got %q, want %q", output, expected)
	}
}

func TestPartOneC(t *testing.T) {
	input := strings.TrimSpace(
		`.....
.....
.##..
.##..
.....`)

	output := PartOne(input)
	expected := "1"

	if output != expected {
		t.Errorf("PartOneB got %q, want %q", output, expected)
	}
}

func TestPartOneD(t *testing.T) {
	input := strings.TrimSpace(
		`#.###
.##.#
##.##
.#.#.
.##.#`)

	output := PartOne(input)
	expected := "1"

	if output != expected {
		t.Errorf("PartOneB got %q, want %q", output, expected)
	}
}

func TestPartOneE(t *testing.T) {
	input := strings.TrimSpace(
		`#..#
.##.
.##.
#..#`)
	output := PartOne(input)
	expected := "2"

	if output != expected {
		t.Errorf("PartOneB got %q, want %q", output, expected)
	}
}

func TestPartOneF(t *testing.T) {
	input := strings.TrimSpace(
		`#.#.#
.....
#.#.#
.....
#.#.#`)
	output := PartOne(input)
	expected := "5"

	if output != expected {
		t.Errorf("PartOneB got %q, want %q", output, expected)
	}
}

func TestPartOneG(t *testing.T) {
	input := strings.TrimSpace(
		`#####
#####
#####
#####
#####`)
	output := PartOne(input)
	expected := "30"

	if output != expected {
		t.Errorf("PartOneB got %q, want %q", output, expected)
	}
}

func TestPartTwoA(t *testing.T) {
	input := `#...#
.....
.....
.....
#...#`

	output := PartTwo(input)
	expected := "1"

	if output != expected {
		t.Errorf("PartTwoA got %q, want %q", output, expected)
	}
}

func TestPartTwoB(t *testing.T) {
	input := `.#...
....#
.....
#....
...#.`

	output := PartTwo(input)
	expected := "1"
	if output != expected {
		t.Errorf("PartTwoB got %q, want %q", output, expected)
	}
}

func TestPartTwoC(t *testing.T) {
	input := `..#..
.....
#...#
.....
..#..`

	output := PartTwo(input)
	expected := "1"
	if output != expected {
		t.Errorf("PartTwoC got %q, want %q", output, expected)
	}
}

func TestPartTwoD(t *testing.T) {
	input := `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

	output := PartTwo(input)
	expected := "6"
	if output != expected {
		t.Errorf("PartTwoD got %q, want %q", output, expected)
	}
}

func TestPartTwoE(t *testing.T) {
	input := `#######
#######
#######
#######
#######
#######
#######`

	output := PartTwo(input)
	expected := "196"
	if output != expected {
		t.Errorf("PartTwoE got %q, want %q", output, expected)
	}
}
