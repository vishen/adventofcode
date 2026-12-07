package main

import (
	"fmt"
	"strings"

	_ "embed"
)

var (
	//go:embed input1
	input1 string
)

func main() {
	/*
			part1(`
		rgbrgbrgbr
		?rv
		o??v???y
		??bg?v??
		??b?????
		???
		`)
	*/
	part1(input1)
	part2(input1)
}

func run(barcode string) int {
	for bucket := 1; bucket <= len(barcode); bucket++ {
		seen := map[int][]string{}

		for j := 0; j < len(barcode); j++ {
			seen[j%bucket] = append(seen[j%bucket], string(barcode[j]))
		}

		valid := true
		for _, values := range seen {
			counts := map[string]int{}
			for _, v := range values {
				if v == "?" {
					continue
				}
				counts[v]++
			}
			if len(counts) > 1 {
				valid = false
			}
		}
		if valid {
			return bucket
		}
	}

	fmt.Println(barcode)
	panic("should not get here")
}

func part1(data string) {
	total := 0
	for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
		t := run(line)
		// fmt.Println(t, line)
		total += t
	}
	fmt.Println(total)
}

func part2(data string) {
	input := strings.Replace(strings.TrimSpace(data), "\n", "", -1)
	total := run(input)
	fmt.Println(total)
}
