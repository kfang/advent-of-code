package day07

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Coordinate struct {
	x, y int
}

type Location struct {
	Id        string
	DependsOn []string
	GetCoord  func(locations map[string]Location, cache map[string]Coordinate) Coordinate
}

var reCoord = regexp.MustCompile(`^([A-Z]+) is at ([0-9]+),([0-9]+)$`)
var reDelta = regexp.MustCompile(`^([A-Z]+) is ([-+]?[0-9]+),([-+]?[0-9]+) from ([A-Z]+)$`)
var reBetween = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)

func parseLocations(input string) map[string]Location {
	locations := make(map[string]Location)

	lines := strings.SplitSeq(input, "\n")
	for line := range lines {
		if m := reCoord.FindStringSubmatch(line); m != nil {
			fmt.Printf("node: %q, coord: (%q, %q)\n", m[1], m[2], m[3])
			id := m[1]
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			coord := Coordinate{x: x, y: y}
			locations[id] = Location{
				Id:        m[1],
				DependsOn: []string{},
				GetCoord: func(locations map[string]Location, cache map[string]Coordinate) Coordinate {
					cache[m[1]] = coord
					return coord
				},
			}
		}

		if m := reDelta.FindStringSubmatch(line); m != nil {
			fmt.Printf("node: %q, delta: (%q, %q), ref: %q\n", m[1], m[2], m[3], m[4])
			id := m[1]
			xd, _ := strconv.Atoi(m[2])
			yd, _ := strconv.Atoi(m[3])

			locations[id] = Location{
				Id:        id,
				DependsOn: []string{m[4]},
				GetCoord: func(locations map[string]Location, cache map[string]Coordinate) Coordinate {
					var coord Coordinate
					if ref, ok := cache[m[4]]; ok {
						coord = Coordinate{
							x: ref.x + xd,
							y: ref.y + yd,
						}
					} else {
						v := locations[m[4]]
						coord = v.GetCoord(locations, cache)
					}

					cache[id] = coord
					return coord
				},
			}
		}

		if m := reBetween.FindStringSubmatch(line); m != nil {
			fmt.Printf("node: %q, beteen: %q, %q\n", m[1], m[2], m[3])
			id := m[1]
			locations[id] = Location{
				Id:        id,
				DependsOn: []string{m[2], m[3]},
				GetCoord: func(locations map[string]Location, cache map[string]Coordinate) Coordinate {
					ptA := locations[m[2]].GetCoord(locations, cache)
					ptB := locations[m[3]].GetCoord(locations, cache)

					xd := (ptB.x - ptA.x) / 2
					yd := (ptB.y - ptA.y) / 2

					return Coordinate{
						x: ptA.x + xd,
						y: ptA.y + yd,
					}
				},
			}
		}
	}

	return locations
}

func PartOne(input string) string {
	locations := parseLocations(input)
	cache := make(map[string]Coordinate)
	coord := locations["SHOVEL"].GetCoord(locations, cache)
	return strconv.Itoa(coord.x) + "," + strconv.Itoa(coord.y)
}

func PartTwo(input string) string {
	locations := parseLocations(input)
	cache := make(map[string]Coordinate)

	locations["SHOVEL"].GetCoord(locations, cache)
	return ""
	//coord := locations["X"].GetCoord(locations)
	//return strconv.Itoa(coord.x) + "," + strconv.Itoa(coord.y)
}
