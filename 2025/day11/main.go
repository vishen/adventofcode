package main

import (
	_ "embed"
	"fmt"
	"strings"
)

var (
	//go:embed input_test
	inputTest string

	//go:embed input_test2
	inputTest2 string

	//go:embed input
	input string
)

func main() {
	part1(input)
	part2(input)
}

func part1(data string) {
	grid := map[string][]string{}

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		p1 := strings.Split(line, ": ")
		p2 := strings.Split(p1[1], " ")
		grid[p1[0]] = append(grid[p1[0]], p2...)
	}

	ends := path1(grid, "you")
	fmt.Println(ends)
}

func path1(grid map[string][]string, start string) int {
	total := 0
	for _, child := range grid[start] {
		if child == "out" {
			return 1
		}
		total += path1(grid, child)
	}
	return total
}

func part2(data string) {
	grid := map[string][]string{}

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		p1 := strings.Split(line, ": ")
		p2 := strings.Split(p1[1], " ")
		grid[p1[0]] = append(grid[p1[0]], p2...)
	}

	ends := path2(grid, "svr", 0)
	fmt.Println(ends)
}

var seen = map[string]int{}

func path2(grid map[string][]string, start string, canScore uint) int {
	key := fmt.Sprintf("%s.%d", start, canScore)
	if times, ok := seen[key]; ok {
		_ = times
		return times
	}
	total := 0
	for _, child := range grid[start] {
		if child == "out" && canScore == 3 {
			return 1
		}

		switch child {
		case "fft":
			canScore |= 1
		case "dac":
			canScore |= 1 << 1
		}
		total += path2(grid, child, canScore)
	}
	seen[key] = total
	return total
}
