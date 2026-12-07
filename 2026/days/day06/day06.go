package day06

import (
	"fmt"
	"strings"
)

type Pair struct{ a, b string }
type Path struct {
	node string
	dist int
}

type Point struct {
	id         string
	x          int
	y          int
	targetDist int
}
type Coord struct {
	x, y int
}

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

func parseToPaths(input string) map[string][]string {
	lines := strings.SplitSeq(input, "\n")
	pairs := []Pair{}
	for line := range lines {
		parts := strings.Split(line, "-")
		left := parts[0]
		right := strings.SplitSeq(parts[1], ",")

		for r := range right {
			pairs = append(pairs, Pair{a: left, b: r})
			pairs = append(pairs, Pair{a: r, b: left})
		}
	}

	conns := make(map[string]map[string]struct{})
	for _, p := range pairs {
		if _, ok := conns[p.a]; ok {
			conns[p.a][p.b] = struct{}{}
		} else {
			v := make(map[string]struct{})
			v[p.b] = struct{}{}
			conns[p.a] = v
		}
	}

	paths := make(map[string][]string)
	for k, v := range conns {
		dest := []string{}
		for d := range v {
			dest = append(dest, d)
		}
		paths[k] = dest
	}

	return paths
}

func getDistanceMap(paths map[string][]string) map[string]map[string]int {
	distances := make(map[string]map[string]int)
	for src, dxs := range paths {
		seen := make(map[string]int)
		seen[src] = 0

		queue := []Path{}
		for _, d := range dxs {
			queue = append(queue, Path{node: d, dist: 1})
			seen[d] = 1
		}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]

			nextNodes := paths[p.node]
			nextDist := p.dist + 1

			for _, nextNode := range nextNodes {
				if _, ok := seen[nextNode]; !ok {
					queue = append(queue, Path{node: nextNode, dist: nextDist})
					seen[nextNode] = nextDist
				}
			}
		}

		distances[src] = seen
	}
	return distances
}

func PartOne(input string) string {
	paths := parseToPaths(strings.TrimSpace(input))

	ecc := make(map[string]int)

	for src, dxs := range paths {
		seen := make(map[string]int)
		seen[src] = 0

		queue := []Path{}
		for _, d := range dxs {
			queue = append(queue, Path{node: d, dist: 1})
			seen[d] = 1
		}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]

			nextNodes := paths[p.node]
			nextDist := p.dist + 1

			for _, nextNode := range nextNodes {
				if _, ok := seen[nextNode]; !ok {
					queue = append(queue, Path{node: nextNode, dist: nextDist})
					seen[nextNode] = nextDist
				}
			}
		}

		max := 0
		for _, v := range seen {
			if v > max {
				max = v
			}
		}

		ecc[src] = max
	}

	minDist := 1000
	minKey := ""
	for k, v := range ecc {
		if v < minDist {
			minDist = v
			minKey = k
		}
	}

	return minKey
}

func PartTwo(input string) string {
	paths := parseToPaths(strings.TrimSpace(input))
	distances := getDistanceMap(paths)

	for k, v := range paths {
		if len(v) == 2 {
			fmt.Println(k, v)
		}
	}

	targetPoint := "2"
	referencePoints := []Point{
		//{id: "1", x: 11, y: 20},
		//{id: "2", x: 10, y: 22},
		//{id: "3", x: 12, y: 20},
		//{id: "1", x: 47, y: 30},
		//{id: "2", x: 29, y: 59},
		//{id: "3", x: 56, y: 35},
		{id: "36", x: 40, y: 0},
		{id: "358", x: 40, y: 40},
		{id: "385", x: 0, y: 0},
		{id: "624", x: 0, y: 40},
	}

	for i := range referencePoints {
		p := &referencePoints[i]
		p.targetDist = distances[p.id][targetPoint]
	}
	fmt.Println(referencePoints)
	// build a set of possible points using the first ref
	coords := []Coord{}
	first := referencePoints[0]
	for xd := 0; xd < first.targetDist; xd++ {
		coords = append(coords,
			Coord{
				x: first.x + xd,
				y: first.y + (first.targetDist - xd),
			},
			Coord{
				x: first.x + xd,
				y: first.y - (first.targetDist - xd),
			},
			Coord{
				x: first.x - xd,
				y: first.y + (first.targetDist - xd),
			},
			Coord{
				x: first.x - xd,
				y: first.y - (first.targetDist - xd),
			},
		)
	}

	validCoords := []Coord{}
	for _, coord := range coords {
		isValid := true
		for _, point := range referencePoints[1:] {
			d := abs(coord.x-point.x) + abs(coord.y-point.y)
			if d != point.targetDist {
				isValid = false
			}
		}

		if isValid {
			//return strconv.Itoa(coord.x) + "," + strconv.Itoa(coord.y)
			validCoords = append(validCoords, coord)
		}
	}

	fmt.Print(validCoords)

	return ""
}
