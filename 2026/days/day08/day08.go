package day08

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type PassSeedInput struct {
	Seed      string
	PassStart int
	PassLen   int
}

type PosRange struct {
	step  int
	start int
	end   int
}

func PartOne(input string) string {
	passSeedInput := PassSeedInput{}
	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.Split(line, ": ")
		if parts[0] == "Seed" {
			passSeedInput.Seed = parts[1]
		}

		if parts[0] == "Password start" {
			passStart, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			passSeedInput.PassStart = passStart
		}

		if parts[0] == "Password length" {
			passLen, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			passSeedInput.PassLen = passLen
		}
	}

	targetLen := passSeedInput.PassStart + passSeedInput.PassLen
	seedStr := []rune(passSeedInput.Seed)

	step := 0
	for len(seedStr) < targetLen {
		next := seedStr[step : step+step+1]
		for _, r := range slices.Backward(next) {
			seedStr = append(seedStr, r)
		}
		step++
	}

	seedStartPos := passSeedInput.PassStart - 1
	seedEndPos := seedStartPos + passSeedInput.PassLen

	return string(seedStr[seedStartPos:seedEndPos])
}

func PartTwo(input string) string {
	passSeedInput := PassSeedInput{}
	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.Split(line, ": ")
		if parts[0] == "Seed" {
			passSeedInput.Seed = parts[1]
		}

		if parts[0] == "Password start" {
			//passStart, _ := strconv.Atoi("100000000000000" + strings.TrimSpace(parts[1]))
			passStart, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			passSeedInput.PassStart = passStart
		}

		if parts[0] == "Password length" {
			passLen, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			passSeedInput.PassLen = passLen
		}
	}

	fmt.Println(passSeedInput)

	pxs := make(map[int]PosRange)

	targetLen := passSeedInput.PassStart + passSeedInput.PassLen
	currLen := len(passSeedInput.Seed)
	step := 1
	for currLen < targetLen {
		start := currLen
		end := start + step - 1
		rng := PosRange{step: step, start: start, end: end}
		pxs[step] = rng
		currLen = end + 1
		step++
		fmt.Println(rng)
	}
	step--

	return ""
}

func findStep(pos int, startStep int, pxs map[int]PosRange) (PosRange, error) {
	for startStep > 0 && startStep <= len(pxs) {
		p := pxs[startStep]
		if p.start <= pos && p.end >= pos {
			return p, nil
		}
		startStep--
	}
	return PosRange{}, fmt.Errorf("no step found for pos")
}
