package main

import (
	"fmt"
	"strconv"
	"strings"

	_ "embed"
)

var (
	//go:embed input1.txt
	input1 string
)

func main() {
	part1(input1)
	part2(input1)
}

func part1(data string) {
	counts := map[string]int{}

	for _, line := range strings.Split(data, "\n") {
		if line == "" {
			continue
		}

		counts[line]++
	}

	found := []string{}
	total := 1
	for i := 0; i < 3; i++ {
		k := findHighest(counts, found)
		total *= mustInt(k)
		found = append(found, k)

	}
	fmt.Println(found)
	fmt.Println(total)
}

func mustInt(k string) int {
	v, _ := strconv.Atoi(k)
	return v
}

func findHighest(counts map[string]int, ignore []string) string {
	hK, hV := "", 0
	for k, v := range counts {
		shouldIgnore := false
		for _, ign := range ignore {
			if k == ign {
				shouldIgnore = true
				break
			}
		}
		if shouldIgnore {
			continue
		}
		if v > hV {
			hK = k
			hV = v
		}
	}
	return hK
}

func part2(data string) {
	counts := map[string]int{}

	for _, line := range strings.Split(data, "\n") {
		if line == "" {
			continue
		}

		counts[line]++
	}

	found := []string{}
	total := 1
	for i := 0; i < 3; i++ {
		k := findLowest(counts, found)
		total *= mustInt(k)
		found = append(found, k)

	}
	fmt.Println(found)
	fmt.Println(total)
}

func findLowest(counts map[string]int, ignore []string) string {
	hK, hV := "", 1_000_000
	for k, v := range counts {
		shouldIgnore := false
		for _, ign := range ignore {
			if k == ign {
				shouldIgnore = true
				break
			}
		}
		if shouldIgnore {
			continue
		}
		if v < hV {
			hK = k
			hV = v
		}
	}
	return hK
}
