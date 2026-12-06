package day05

import (
	"regexp"
	"strconv"
	"strings"
)

type Directive struct {
	Token string
	Exec  func(input int) int
}

var reConst = regexp.MustCompile(`^\[(\d)\]$`)
var reMult = regexp.MustCompile(`^\[\*(\d+)\]$`)
var reDiv = regexp.MustCompile(`^\[/(\d+)\]$`)
var reReplace = regexp.MustCompile(`^\[(\d)->(\d)\]$`)
var reOct = regexp.MustCompile(`^\[oct\]$`)
var reBksp = regexp.MustCompile(`^\[bksp\]$`)

func parseToDirectives(input string) []Directive {
	tokens := strings.Split(strings.TrimSpace(input), " ")
	directives := []Directive{}
	for _, token := range tokens {
		if m := reConst.FindStringSubmatch(token); m != nil {
			d := Directive{Token: token, Exec: func(input int) int {
				c, _ := strconv.Atoi(m[1])
				return input*10 + c
			}}
			directives = append(directives, d)
		}

		if m := reMult.FindStringSubmatch(token); m != nil {
			d := Directive{Token: token, Exec: func(input int) int {
				c, _ := strconv.Atoi(m[1])
				return input * c
			}}
			directives = append(directives, d)
		}

		if m := reDiv.FindStringSubmatch(token); m != nil {
			d := Directive{Token: token, Exec: func(input int) int {
				c, _ := strconv.Atoi(m[1])
				return input / c
			}}
			directives = append(directives, d)
		}

		if m := reReplace.FindStringSubmatch(token); m != nil {
			d := Directive{Token: token, Exec: func(input int) int {
				a := m[1]
				b := m[2]
				next := strings.ReplaceAll(strconv.Itoa(input), a, b)
				c, _ := strconv.Atoi(next)
				return c
			}}
			directives = append(directives, d)
		}

		if reOct.MatchString(token) {
			d := Directive{Token: token, Exec: func(input int) int {
				s := strconv.FormatInt(int64(input), 8)
				c, _ := strconv.Atoi(s)
				return c
			}}
			directives = append(directives, d)
		}

		if reBksp.MatchString(token) {
			d := Directive{Token: token, Exec: func(input int) int {
				return input / 10
			}}
			directives = append(directives, d)
		}
	}

	return directives
}

func PartOne(input string) string {
	maxDirectives := 3
	directives := parseToDirectives(input)
	seen := make(map[int]string)
	seen[0] = ""

	currDirCount := 0
	displays := []int{0}
	for currDirCount < maxDirectives {
		for _, display := range displays {
			for _, directive := range directives {
				next := directive.Exec(display)
				if _, ok := seen[next]; ok {
					continue
				}

				digits := strconv.Itoa(next)
				if len(digits) > 4 {
					continue
				}

				seen[next] = seen[display] + " " + directive.Token
				displays = append(displays, next)
			}
		}
		currDirCount++
	}

	total := 0
	for k, _ := range seen {
		total += k
	}
	return strconv.Itoa(total)
}

func PartTwo(input string) string {
	directives := parseToDirectives(input)
	seen := make(map[int]string)
	seen[0] = ""

	displays := []int{0}
	for len(displays) > 0 {
		display := displays[0]
		displays = displays[1:]

		for _, directive := range directives {
			next := directive.Exec(display)
			if _, ok := seen[next]; ok {
				continue
			}

			digits := strconv.Itoa(next)
			if len(digits) > 4 {
				continue
			}

			seen[next] = seen[display] + " " + directive.Token
			displays = append(displays, next)
		}
	}

	total := 0
	for k, _ := range seen {
		total += k
	}
	return strconv.Itoa(total)
}
