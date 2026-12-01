package main

import (
	_ "embed"
	"fmt"
	"sort"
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
	// part1(inputTest)
	part1(input)
	part2(inputTest)
	part2(input)
}

func part1(data string) {
	var ranges [][2]int
	fresh := 0
	for i, part := range strings.Split(data, "\n\n") {
		if len(part) == 0 {
			continue
		}
		for _, line := range strings.Split(part, "\n") {
			if len(line) == 0 {
				continue
			}
			if i == 0 {
				rParts := strings.Split(line, "-")
				num1, _ := strconv.Atoi(rParts[0])
				num2, _ := strconv.Atoi(rParts[1])

				ranges = append(ranges, [2]int{num1, num2})
				continue
			}

			num, _ := strconv.Atoi(line)
			for _, r := range ranges {
				if num >= r[0] && num <= r[1] {
					fresh++
					break
				}
			}
		}
	}
	fmt.Println(fresh)
}

func part2(data string) {
	var ranges [][2]int

	for i, part := range strings.Split(data, "\n\n") {
		if len(part) == 0 {
			continue
		}
		for _, line := range strings.Split(part, "\n") {
			if len(line) == 0 {
				continue
			}
			if i == 0 {
				rParts := strings.Split(line, "-")
				num1, _ := strconv.Atoi(rParts[0])
				num2, _ := strconv.Atoi(rParts[1])

				ranges = append(ranges, [2]int{num1, num2})
				continue
			}
			break
		}
	}
	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i][0] < ranges[j][0]
	})

	fresh := 0

	start := ranges[0][0]
	end := ranges[0][1]
	for _, r := range ranges[1:] {
		if r[0] > end {
			fresh += (end - start) + 1
			start = r[0]
			end = r[1]
		} else if (r[0] < end && end < r[1]) || r[0] == end {
			end = r[1]
		}
	}

	fresh += (end - start) + 1

	fmt.Println(fresh)
}
