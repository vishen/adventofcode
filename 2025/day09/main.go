package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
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

type XY struct {
	X, Y int
}

func part1(data string) {
	grid := []XY{}
	clear(seen)

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		lineSplit := strings.Split(line, ",")

		x, _ := strconv.Atoi(lineSplit[0])
		y, _ := strconv.Atoi(lineSplit[1])

		grid = append(grid, XY{x, y})
	}

	largest := 0
	for i, xy1 := range grid {
		for _, xy2 := range grid[i:] {
			size := (abs(xy1.X-xy2.X) + 1) * (abs(xy1.Y-xy2.Y) + 1)
			if size > largest {
				largest = size
			}
		}
	}

	fmt.Println(largest)
}

func part2(data string) {
	grid := []XY{}

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		lineSplit := strings.Split(line, ",")

		x, _ := strconv.Atoi(lineSplit[0])
		y, _ := strconv.Atoi(lineSplit[1])

		grid = append(grid, XY{x, y})
	}

	largest := 0
	for i, xy1 := range grid {
		for y, xy2 := range grid {
			if xy1 == xy2 {
				continue
			}
			xy3 := xy1
			xy3.Y = xy2.Y
			xy4 := xy1
			xy4.X = xy2.X

			minX, maxX := min(xy1.X, xy2.X, xy3.X, xy4.X), max(xy1.X, xy2.X, xy3.X, xy4.X)
			minY, maxY := min(xy1.Y, xy2.Y, xy3.Y, xy4.Y), max(xy1.Y, xy2.Y, xy3.Y, xy4.Y)

			fmt.Println(i, y)

			if !inPolygon(xy3, grid) || !inPolygon(xy4, grid) {
				continue
			}

			// NOTE: We only check the edges of the rectangle. This seems to be sufficient for
			// my adventofcode problem, but doesn't check every point in the rectangle.
			// It's also very slow, unsure how to make it quicker.
			valid := true
			for y := minY; y <= maxY; y++ {
				if !inPolygon(XY{minX, y}, grid) || !inPolygon(XY{maxX, y}, grid) {
					valid = false
					break
				}

			}
			for x := minX; x <= maxX; x++ {
				if !inPolygon(XY{x, minY}, grid) || !inPolygon(XY{x, maxY}, grid) {
					valid = false
					break
				}
			}
			if !valid {
				continue
			}
			size := (abs(xy1.X-xy2.X) + 1) * (abs(xy1.Y-xy2.Y) + 1)
			if size > largest {
				largest = size
			}
		}
	}

	fmt.Println(largest)
}

var seen = map[XY]bool{}

// taken from https://chatgpt.com/c/694de324-5344-8321-b89e-453d3b369804
func inPolygon(p XY, poly []XY) bool {
	if inside, ok := seen[p]; ok {
		return inside
	}

	n := len(poly)

	// 1. Boundary test
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		if onSegment(p, poly[i], poly[j]) {
			return true
		}
	}

	// 2. Ray cast
	inside := false
	j := n - 1
	for i := 0; i < n; i++ {
		pi, pj := poly[i], poly[j]
		if ((pi.Y > p.Y) != (pj.Y > p.Y)) &&
			(p.X < (pj.X-pi.X)*(p.Y-pi.Y)/(pj.Y-pi.Y)+pi.X) {
			inside = !inside
		}
		j = i
	}
	seen[p] = inside
	return inside
}

// taken from https://chatgpt.com/c/694de324-5344-8321-b89e-453d3b369804
func onSegment(p, a, b XY) bool {
	const eps = 1e-9

	// cross product must be zero (colinear)
	cross := (p.Y-a.Y)*(b.X-a.X) - (p.X-a.X)*(b.Y-a.Y)
	if math.Abs(float64(cross)) > eps {
		return false
	}

	// dot product must be between 0 and |b-a|²
	dot := (p.X-a.X)*(b.X-a.X) + (p.Y-a.Y)*(b.Y-a.Y)
	if dot < 0 {
		return false
	}

	lenSq := (b.X-a.X)*(b.X-a.X) + (b.Y-a.Y)*(b.Y-a.Y)
	if dot > lenSq {
		return false
	}

	return true
}

/*
func part2(data string) {
	grid := []XY{}

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		lineSplit := strings.Split(line, ",")

		x, _ := strconv.Atoi(lineSplit[0])
		y, _ := strconv.Atoi(lineSplit[1])

		grid = append(grid, XY{x, y})
	}

	largest := 0
	for _, xy1 := range grid {
		for _, xy2 := range grid {
			if xy1 == xy2 {
				continue
			}
			xy3 := xy1
			xy3.Y = xy2.Y
			xy4 := xy1
			xy4.X = xy2.X

			xy3xValid := false
			xy3yValid := false
			xy4xValid := false
			xy4yValid := false

			fmt.Println("POINTS:", xy1, xy2)
			fmt.Println("OTHER:", xy3, xy4)
			for gi, g2 := range grid[1:] {
				g1 := grid[gi]
				minX, maxX := min(g1.X, g2.X), max(g1.X, g2.X)
				minY, maxY := min(g1.Y, g2.Y), max(g1.Y, g2.Y)

				fmt.Println(g1, g2, minX, maxX, minY, maxY)

				if minX != maxX && minX <= xy3.X && xy3.X <= maxX {
					xy3xValid = true
					fmt.Println("xy3xValid")
				}
				if minX != maxX && minX <= xy4.X && xy4.X <= maxX {
					fmt.Println("xy4xValid")
					xy4xValid = true
				}
				if minY != maxY && minY <= xy3.Y && xy3.Y <= maxY {
					fmt.Println("xy3yValid")
					xy3yValid = true
				}
				if minY != maxY && minY <= xy4.Y && xy4.Y <= maxY {
					fmt.Println("xy4yValid")
					xy4yValid = true
				}
			}
			if !xy3xValid || !xy3yValid || !xy4xValid || !xy4yValid {
				continue
			}
			size := (abs(xy1.X-xy2.X) + 1) * (abs(xy1.Y-xy2.Y) + 1)
			fmt.Println("FOUND:", size, xy1, xy2)
			if size > largest {
				largest = size
			}
		}
	}

	fmt.Println(largest)
}
*/

func abs(val int) int {
	if val < 0 {
		return -val
	}
	return val
}
