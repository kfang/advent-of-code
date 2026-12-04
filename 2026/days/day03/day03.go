package day03

import (
	"strconv"
	"strings"
)

func inputToGrid(input string) [][]rune {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	grid := [][]rune{}

	for _, l := range lines {
		grid = append(grid, []rune(l))
	}

	return grid
}

func PartOne(input string) string {
	grid := inputToGrid(input)

	boxes := 0
	for y := 0; y < len(grid); y++ {
		row := grid[y]
		for x := 0; x < len(row); x++ {
			// northwest corner
			nw := row[x]
			if nw != '#' {
				continue
			}

			// box or no box?
			for d := 1; d < len(row); d++ {
				if x+d >= len(row) {
					break
				}
				if y+d >= len(grid) {
					break
				}
				ne := grid[y][x+d]
				sw := grid[y+d][x]
				se := grid[y+d][x+d]

				if nw == '#' && ne == '#' && sw == '#' && se == '#' {
					boxes++
				}
			}
		}
	}

	return strconv.Itoa(boxes)
}

func PartTwo(input string) string {
	grid := inputToGrid(input)

	boxes := 0
	for y := 0; y < len(grid); y++ {
		row := grid[y]
		for x := 0; x < len(row); x++ {
			// northwest corner
			r := row[x]
			if r != '#' {
				continue
			}

			// box or no box?
			for d := 1; d < len(row); d++ {
				nwPos := []int{y, x}
				nePos := []int{y, x + d}
				swPos := []int{y + d, x}
				sePos := []int{y + d, x + d}

				for rot := 0; rot < d; rot++ {
					if nwPos[0] >= len(grid) || nwPos[1] >= len(row) {
						continue
					}
					nw := grid[nwPos[0]][nwPos[1]]

					if nePos[0]+rot >= len(grid) || nePos[1]-rot < 0 || nePos[1]-rot >= len(row) {
						continue
					}
					//fmt.Printf("d=%d, rot=%d, nw (%d, %d), ne (%d, %d)\n", d, rot, nwPos[0], nwPos[1], nePos[0]+rot, nePos[1]-rot)
					ne := grid[nePos[0]+rot][nePos[1]-rot]

					if swPos[0]-rot < 0 || swPos[0]-rot >= len(grid) || swPos[1]-rot < 0 {
						continue
					}
					//fmt.Printf("d=%d, rot=%d, nw (%d, %d), sw (%d, %d)\n", d, rot, nwPos[0], nwPos[1], swPos[0]-rot, swPos[1]-rot)
					sw := grid[swPos[0]-rot][swPos[1]-rot]

					if sePos[1]-rot-rot < 0 || sePos[0] >= len(grid) {
						continue
					}
					//fmt.Printf("d=%d, rot=%d, nw (%d, %d), se (%d, %d)\n", d, rot, nwPos[0], nwPos[1], sePos[0], sePos[1]-rot)
					se := grid[sePos[0]][sePos[1]-rot-rot]

					if nw == '#' && ne == '#' && sw == '#' && se == '#' {
						boxes++
					}
				}

			}
		}
	}

	return strconv.Itoa(boxes)
}
