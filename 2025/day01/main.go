package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

var (
	//go:embed input1
	input1 string

	//go:embed input_part1
	inputPart1 string
)

func main() {
	part1(inputPart1)
	part2(inputPart1)
}

func part1(data string) {
	total := 0
	dial := 50

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		val, _ := strconv.Atoi(line[1:])
		if line[0] == 'L' {
			dial = ((dial - val) + 100) % 100
		} else {
			dial = (dial + val) % 100
		}

		if dial == 0 {
			total += 1
		}
	}
	fmt.Println(total)
}

func part2(data string) {
	total := 0
	dial := 50

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		val, _ := strconv.Atoi(line[1:])

		if line[0] == 'L' {
			for i := 0; i < val; i++ {
				dial = ((dial - 1) + 100) % 100
				if dial == 0 {
					total += 1
				}
			}
		} else {
			for i := 0; i < val; i++ {
				dial = (dial + 1) % 100
				if dial == 0 {
					total += 1
				}
			}
		}
	}
	fmt.Println(total)
}
