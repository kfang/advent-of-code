package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"advent-of-code/days/day01"
	"advent-of-code/days/day02"
	"advent-of-code/days/day03"
	"advent-of-code/days/day04"
	"advent-of-code/days/day05"
	"advent-of-code/days/day06"
	"advent-of-code/days/day07"
	"advent-of-code/days/day08"
)

type Day struct {
	Name  string
	Part1 func(input string) string
	Part2 func(input string) string
}

// Register each day here as you write it.
var days = map[string]Day{
	"01": {"Day 1", day01.PartOne, day01.PartTwo},
	"02": {"Day 2", day02.PartOne, day02.PartTwo},
	"03": {"Day 3", day03.PartOne, day03.PartTwo},
	"04": {"Day 4", day04.PartOne, day04.PartTwo},
	"05": {"Day 5", day05.PartOne, day05.PartTwo},
	"06": {"Day 6", day06.PartOne, day06.PartTwo},
	"07": {"Day 7", day07.PartOne, day07.PartTwo},
	"08": {"Day 8", day08.PartOne, day08.PartTwo},
}

func runDay(dayArg string) bool {
	day, ok := days[dayArg]
	if !ok {
		fmt.Printf("unknown day %q (available: ", dayArg)
		for name := range days {
			fmt.Printf("%s ", name)
		}
		fmt.Println(")")
		return false
	}

	inputPath := filepath.Join("days", "day"+dayArg, "input.txt")
	data, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Printf("%s: cannot read input %s: %v\n", day.Name, inputPath, err)
		return false
	}
	input := string(data)

	fmt.Printf("%s\n", day.Name)
	fmt.Printf("Part 1: %s\n", day.Part1(input))
	fmt.Printf("Part 2: %s\n", day.Part2(input))
	return true
}

func main() {
	dayArg := "01"
	if len(os.Args) > 1 {
		dayArg = os.Args[1]
	}

	if dayArg == "all" {
		// sort day keys for deterministic output
		keys := make([]string, 0, len(days))
		for k := range days {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			runDay(k)
		}
		return
	}

	if dayArg == "list" {
		keys := make([]string, 0, len(days))
		for k := range days {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s  %s\n", k, days[k].Name)
		}
		return
	}

	if !runDay(dayArg) {
		os.Exit(1)
	}
}
