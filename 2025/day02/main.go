package main

import (
	_ "embed"
	"fmt"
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
	part2(input)
}

func part1(data string) {
	total := 0
	for _, r := range strings.Split(data, ",") {
		rParts := strings.Split(strings.TrimSpace(r), "-")
		v1, _ := strconv.Atoi(rParts[0])
		v2, _ := strconv.Atoi(rParts[1])

		for i := v1; i <= v2; i++ {
			s := strconv.Itoa(i)
			if len(s)&1 == 1 {
				continue
			}

			if s[0:len(s)/2] == s[len(s)/2:] {
				total += i
			}
		}
	}
	fmt.Println(total)
}

func part2(data string) {
	total := 0
	for _, r := range strings.Split(data, ",") {
		rParts := strings.Split(strings.TrimSpace(r), "-")
		v1, _ := strconv.Atoi(rParts[0])
		v2, _ := strconv.Atoi(rParts[1])

		for i := v1; i <= v2; i++ {
			s := strconv.Itoa(i)

			//fmt.Println("#############")
			//fmt.Println(s)
			for r := 1; r <= len(s)/2; r++ {
				part := s[0:r]
				//	fmt.Println(r, s[0:r])
				repeated := 0
				for i := 0; i < len(s); i += r {
					if i+r > len(s) {
						break
					}
					//fmt.Println(">", s[i:i+r])
					if part != s[i:i+r] {
						break
					}
					repeated++
				}
				if repeated > 0 {
					if r*repeated == len(s) {
						//fmt.Println("repeated", i)
						total += i
						break
					}
				}
			}
		}
	}
	fmt.Println(total)
}
