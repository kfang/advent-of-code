package day04

import (
	"slices"
	"strconv"
	"strings"
)

func checkPattern(pattern string, line string) bool {
	isValid := true
	for pos, r := range line {
		if r == '?' {
			// wildcard, can match anything
			continue
		}

		if r != []rune(pattern)[pos%len(pattern)] {
			isValid = false
			break
		}
	}

	return isValid
}

func getPatterns(base string, rest []rune, cxs []rune) []string {
	patterns := []string{}
	if len(rest) == 0 {
		return patterns
	}

	r := rest[0]
	nextBases := []string{}
	if r != '?' {
		nextBases = append(nextBases, base+string(r))
	} else {
		for _, c := range cxs {
			nextBases = append(nextBases, base+string(c))
		}
	}

	for _, nextBase := range nextBases {
		patterns = append(patterns, nextBase)
		for _, p := range getPatterns(nextBase, rest[1:], cxs) {
			patterns = append(patterns, p)
		}
	}

	return patterns
}

func getMinLen(line []rune) int {
	currLen := 1

	for currLen < len(line) {
		buckets := make(map[int][]rune)

		for i, r := range line {
			bIdx := i % currLen
			rxs, ok := buckets[bIdx]
			if !ok {
				buckets[bIdx] = []rune{r}
			} else {
				buckets[bIdx] = append(rxs, r)
			}
		}

		isValid := true
		for _, v := range buckets {
			//fmt.Printf("l: %d, n: %d, %s\n", currLen, b, string(v))
			c := ' '
			for _, r := range v {
				if r == '?' {
					continue
				}
				if c == ' ' {
					c = r
					continue
				}
				if r != c {
					isValid = false
					break
				}
			}
			if !isValid {
				break
			}
		}

		if isValid {
			return currLen
		}

		currLen++
	}

	return -1
}

func MinInstructions(line string) int {
	// map out all possible characters in the pattern.
	possibleChars := make(map[rune]bool)
	for _, r := range line {
		_, ok := possibleChars[r]
		if !ok {
			possibleChars[r] = true
		}
	}

	// just return one if its all '?'
	_, hasWild := possibleChars['?']
	if len(possibleChars) == 1 && hasWild {
		return 1
	}

	// get all potential patterns with the possible characters
	cxs := make([]rune, 0, len(possibleChars))
	for k := range possibleChars {
		if k != '?' {
			cxs = append(cxs, k)
		}
	}
	patterns := getPatterns("", []rune(line), cxs)
	slices.SortFunc(patterns, func(a string, b string) int {
		return len(a) - len(b)
	})

	// go through each pattern and check
	for _, pattern := range patterns {
		isValid := checkPattern(pattern, line)
		if isValid {
			return len(pattern)
		}
	}

	return 0
}

func PartOne(input string) string {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	total := 0
	for _, l := range lines {
		p := getMinLen([]rune(l))
		total += p
	}
	return strconv.Itoa(total)
}

func PartTwo(input string) string {
	line := strings.TrimSpace(strings.ReplaceAll(input, "\n", ""))
	return strconv.Itoa(getMinLen([]rune(line)))
}
