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
	part2(input)
}

type YX struct {
	Y, X int
}

func part1(data string) {

	grid := map[YX]bool{}
	for y, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}
		for x, ch := range line {
			if ch == '@' {
				grid[YX{y, x}] = true
			}
		}
	}

	dirs := []YX{
		{1, 0},
		{-1, 0},
		{0, 1},
		{0, -1},

		{1, 1},
		{-1, 1},
		{1, -1},
		{-1, -1},
	}

	total := 0
	for yx := range grid {
		around := 0
		for _, dir := range dirs {
			y := yx.Y + dir.Y
			x := yx.X + dir.X
			if _, ok := grid[YX{y, x}]; ok {
				around += 1
			}
		}
		if around < 4 {
			total += 1
		}
	}
	fmt.Println(total)
}

func part2(data string) {

	grid := map[YX]bool{}
	for y, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}
		for x, ch := range line {
			if ch == '@' {
				grid[YX{y, x}] = true
			}
		}
	}

	dirs := []YX{
		{1, 0},
		{-1, 0},
		{0, 1},
		{0, -1},

		{1, 1},
		{-1, 1},
		{1, -1},
		{-1, -1},
	}

	total := 0
	for {
		remove := map[YX]bool{}
		for yx, set := range grid {
			if !set {
				continue
			}
			around := 0
			for _, dir := range dirs {
				y := yx.Y + dir.Y
				x := yx.X + dir.X
				nYX := YX{y, x}
				if set := grid[nYX]; set {
					around += 1
				}
			}
			if around < 4 {
				remove[yx] = true
				total += 1
			}
		}
		if len(remove) == 0 {
			break
		}
		for rYX := range remove {
			grid[rYX] = false
		}
	}
	fmt.Println(total)
}
