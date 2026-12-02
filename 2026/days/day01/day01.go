package day01

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type Pair struct {
	Id    int
	Count int
}

func inputToSortedSlice(input string) []Pair {
	lines := strings.Split(input, "\n")
	counts := make(map[int]int)

	for _, l := range lines {
		if l == "" {
			continue
		}

		key, err := strconv.Atoi(l)
		if err != nil {
			panic(err)
		}

		_, ok := counts[key]
		if ok {
			counts[key]++
		} else {
			counts[key] = 1
		}
	}

	pairs := []Pair{}
	for k, v := range counts {
		pairs = append(pairs, Pair{Id: k, Count: v})
	}

	return pairs
}

func PartOne(input string) string {
	pairs := inputToSortedSlice(input)
	slices.SortFunc(pairs, func(a Pair, b Pair) int {
		return cmp.Compare(b.Count, a.Count)
	})
	result := pairs[0].Id * pairs[1].Id * pairs[2].Id

	return strconv.Itoa(result)
}

func PartTwo(input string) string {
	pairs := inputToSortedSlice(input)
	slices.SortFunc(pairs, func(a Pair, b Pair) int {
		return cmp.Compare(a.Count, b.Count)
	})
	result := pairs[0].Id * pairs[1].Id * pairs[2].Id
	return strconv.Itoa(result)
}
