package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	//go:embed sample
	sample string

	//go:embed sample2
	sample2 string

	//go:embed input1
	input string
)

func main() {
	//part1(sample)
	//part1(input)
	//part2(sample2)
	part2(input)
}

func part1(data string) {
	parts := strings.Split(data, "\n")

	regA := num(strings.Split(parts[0], ": ")[1])
	regB := num(strings.Split(parts[1], ": ")[1])
	regC := num(strings.Split(parts[2], ": ")[1])

	program := nums(strings.Split(strings.Split(parts[4], ": ")[1], ","))

	output := run(regA, regB, regC, program)
	for i, o := range output {
		if i > 0 {
			fmt.Print(",")
		}
		fmt.Print(o)
	}
	fmt.Println()
}

func part2(data string) {
	parts := strings.Split(data, "\n")

	program := nums(strings.Split(strings.Split(parts[4], ": ")[1], ","))
	for a := 1; a < 2; a++ {
		output := run(a, 0, 0, program)
		if eq(output, program) {
			fmt.Println("aaaaaa", a)
			break
		}
		fmt.Println(program, output)
		break
	}

}

func run(regA, regB, regC int, program []int) []int {
	val := func(v int) int {
		switch v {
		default:
			return v
		case 4:
			return regA
		case 5:
			return regB
		case 6:
			return regC
		}
	}

	var output []int
	pc := 0
	for {
		if pc >= len(program) {
			break
		}
		opcode, operand := program[pc], program[pc+1]
		pc += 2

		combo := val(operand)
		switch opcode {
		case 0:
			regA = regA / pow(2, combo)
			fmt.Println("00000", combo)
		case 1:
			regB = regB ^ operand
			fmt.Println("1111111", operand)
		case 2:
			regB = combo % 8
			fmt.Println("22222222", combo)
		case 3:
			if regA != 0 {
				pc = operand
			}
		case 4:
			regB = regB ^ regC
			fmt.Println("33333333", regC)
		case 5:
			output = append(output, combo%8)
			fmt.Println("55555", combo, combo%8)
		case 6:
			regB = regA / pow(2, combo)
			fmt.Println("666666666666", combo)
		case 7:
			regC = regA / pow(2, combo)
			fmt.Println("777777777777", combo)
		}
	}
	return output
}

func num(n string) int {
	i, _ := strconv.Atoi(n)
	return i
}

func nums(ns []string) []int {
	var is []int
	for _, n := range ns {
		is = append(is, num(n))
	}
	return is
}

func pow(x, y int) int {
	return int(math.Pow(float64(x), float64(y)))
}

func eq(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
