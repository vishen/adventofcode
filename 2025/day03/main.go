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
	part1(inputTest)
	part1(input)
	part2(inputTest)
	part2(input)
}

func part1(data string) {
	total := 0
	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		max := 0
		pos := 0

		for i, ch := range line[:len(line)-1] {
			num := int(ch - '0')
			if num > max {
				max = num
				pos = i
			}
		}

		max2 := 0
		for _, ch := range line[pos+1:] {
			num := int(ch - '0')
			if num > max2 {
				max2 = num
			}
		}

		total += (max*10 + max2)
	}
	fmt.Println(total)
}

func part2(data string) {
	total := 0
	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		start := 0
		inner := 0

		for l := 11; l >= 0; l-- {
			last := 0
			next := 0
			for i, ch := range line[start : len(line)-l] {
				num := int(ch - '0')
				if num > last {
					last = num
					next = start + i
				}
			}
			start = next + 1
			inner = (inner * 10) + last
		}
		total += inner
	}
	fmt.Println(total)
}
