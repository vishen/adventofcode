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
	part1(inputTest)
	part1(input)
	part2(inputTest)
	part2(input)
}

func part1(data string) {

	var inputs [][]string
	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		var input []string
		for _, part := range strings.Split(line, " ") {
			if part != "" {
				input = append(input, part)
			}
		}
		inputs = append(inputs, input)
	}

	C := len(inputs[0])
	R := len(inputs)

	total := 0
	for c := 0; c < C; c++ {
		op := inputs[R-1][c]
		t := 0
		for r := 0; r < R-1; r++ {
			num, _ := strconv.Atoi(inputs[r][c])
			if op == "*" {
				if t == 0 {
					t = 1
				}
				t *= num
			} else {
				t += num
			}
		}
		total += t
	}
	fmt.Println(total)
}

func part2(data string) {

	lines := strings.Split(strings.Trim(data, "\n"), "\n")

	C := len(lines[0])
	R := len(lines)

	total := 0
	nums := []int{}
	for c := C - 1; c >= 0; c-- {
		num := 0
		var op byte
		for r := 0; r < R; r++ {
			ch := lines[r][c]
			if ch >= '0' && ch <= '9' {
				num = (num * 10) + int(ch-'0')
			}
			if ch == '+' || ch == '*' {
				op = ch
			}
		}
		if num > 0 {
			nums = append(nums, num)
		}

		if op != 0 {
			t := 0
			switch op {
			case '+':
				for _, n := range nums {
					t += n
				}
			case '*':
				tmp := 1
				for _, n := range nums {
					tmp *= n
				}
				t += tmp
			}

			total += t
			nums = []int{}
			op = ' '
		}
	}
	fmt.Println(total)
}
