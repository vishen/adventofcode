package main

import (
	_ "embed"
	"fmt"
	"strings"
)

var (
	//go:embed input_test
	inputTest string

	//go:embed input
	input string
)

func main() {
	part1(input)
	part2(inputTest)
	part2(input)
}

type YX struct {
	Y int
	X int
}

func part1(data string) {
	grid := map[YX]rune{}

	Y := 0

	start := YX{}

	for y, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		for x, ch := range line {
			if ch == 'S' || ch == '^' {
				grid[YX{y, x}] = ch
				if ch == 'S' {
					start = YX{y, x}
				}
			}
		}
		Y = y
	}

	beam := YX{start.Y + 1, start.X}
	grid[beam] = 'B'
	beamsSplit := 0

	for {
		newGrid := map[YX]rune{}
		moved := 0

		for yx, v := range grid {
			if v != 'B' {
				newGrid[yx] = v
				continue
			}

			nvDown := YX{yx.Y + 1, yx.X}
			if grid[nvDown] == '^' {
				nvDownLeft := YX{yx.Y + 1, yx.X - 1}
				nvDownRight := YX{yx.Y + 1, yx.X + 1}

				newGrid[nvDownLeft] = 'B'
				newGrid[nvDownRight] = 'B'

				beamsSplit += 1
			} else {
				newGrid[nvDown] = 'B'
			}

			if nvDown.Y < Y {
				moved++
			}

		}
		grid = newGrid

		if moved == 0 {
			break
		}
	}

	fmt.Println(beamsSplit)
}

func part2(data string) {
	grid := map[YX]rune{}

	Y := 0

	start := YX{}

	for y, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		for x, ch := range line {
			if ch == 'S' || ch == '^' {
				grid[YX{y, x}] = ch
				if ch == 'S' {
					start = YX{y, x}
				}
			}
		}
		Y = y
	}

	seen := map[YX]int{}

	var path func(cur YX) int
	path = func(cur YX) int {
		if paths, ok := seen[cur]; ok {
			return paths
		}

		if cur.Y == Y {
			return 1
		}

		cur.Y += 1

		_, splitter := grid[cur]
		if !splitter {
			return path(cur)
		}

		paths := 0
		{
			nYX := YX{cur.Y, cur.X - 1}
			ps := path(nYX)
			seen[nYX] = ps
			paths += ps
		}
		{
			nYX := YX{cur.Y, cur.X + 1}
			ps := path(nYX)
			seen[nYX] = ps
			paths += ps
		}
		return paths
	}

	fmt.Println(path(start))
}

func printGrid(grid map[YX]rune, Y, X int) {

	for y := 0; y <= Y; y++ {
		for x := 0; x <= X; x++ {
			switch grid[YX{y, x}] {
			case 'S':
				fmt.Print("S")
			case '^':
				fmt.Print("^")
			case 'B':
				fmt.Print("|")
			default:
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
}
