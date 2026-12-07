package main

import (
	"fmt"
	"strings"

	_ "embed"
)

var (
	//go:embed input1
	input1 string

	//go:embed test1
	test1 string

	//go:embed test2
	test2 string
)

func main() {
	//part1(test1)
	//part1(test2)
	part1(input1)
}

type XY struct {
	X, Y int
}

func part1(data string) {
	grid := map[XY]struct{}{}
	maxX, maxY := 0, 0
	for y, line := range strings.Split(strings.TrimSpace(data), "\n") {
		for x, ch := range line {
			if ch == '#' {
				grid[XY{x, y}] = struct{}{}
			}
		}
		maxX = len(line)
		maxY += 1
	}
	// fmt.Println(maxX, maxY, len(grid))

	squares := 0
	for tree := range grid {
		for x := tree.X + 1; x < maxX; x++ {
			diff := x - tree.X
			square := []XY{
				XY{x, tree.Y},
				XY{tree.X, tree.Y + diff},
				XY{x, tree.Y + diff},
			}

			found := true
			for _, sq := range square {
				if _, ok := grid[sq]; !ok {
					found = false
					break
				}
			}
			if !found {
				continue
			}
			squares++
		}
	}
	fmt.Println(squares)
}
