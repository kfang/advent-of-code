package day02

import (
	"strconv"
	"strings"
)

var pattern = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func patternDistances() map[string]int {
	l := len(pattern)
	distances := make(map[string]int)

	for i := 0; i < l; i++ {
		curr := pattern[i]
		for d := 1; d <= l; d++ {
			target := pattern[(i+d)%l]
			pair := string(curr) + string(target)
			distances[pair] = d
		}
	}

	return distances
}

func PartOne(input string) string {
	distances := patternDistances()
	letters := []rune(input)

	total := 0
	for i := 0; i < len(letters); i++ {
		var pair string
		if i == 0 {
			pair = "r" + string(letters[i])
		} else {
			pair = string(letters[i-1]) + string(letters[i])
		}
		dist := distances[pair]
		total += dist
	}

	return strconv.Itoa(total)
}

func PartTwo(input string) string {
	distances := patternDistances()
	counts := make(map[rune]int)

	for _, c := range strings.TrimSpace(input) {
		_, ok := counts[c]
		if ok {
			counts[c]++
		} else {
			counts[c] = 1
		}
	}

	curr := 'r'
	total := 0
	for {
		candidates := []rune{}
		for k, v := range counts {
			if v > 0 {
				candidates = append(candidates, k)
			}
			if v < 0 {
				panic("value cannot be less than zero")
			}
		}

		if len(candidates) == 0 {
			break
		}

		maxDist := -1
		nextCurr := ' '
		for _, r := range candidates {
			pair := string(curr) + string(r)
			dist := distances[pair]

			if dist > maxDist {
				maxDist = dist
				nextCurr = r
			}
		}
		if nextCurr == ' ' {
			panic("no candidate")
		}

		counts[nextCurr]--
		curr = nextCurr
		total += maxDist

	}

	return strconv.Itoa(total)
}
