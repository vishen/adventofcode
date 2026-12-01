package main

import (
	_ "embed"
	"fmt"
	"math"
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
	// part1(inputTest, 10)
	part1(input, 1000)
	// part2(inputTest)
	part2(input)
}

type XYZ struct {
	X, Y, Z int
}

type box struct {
	xyz     XYZ
	circuit int
}

type distance struct {
	dist       float64
	box1, box2 box
}

func part1(data string, connections int) {
	boxes := []box{}

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		numbers := strings.Split(line, ",")

		xyz := XYZ{}
		xyz.X, _ = strconv.Atoi(numbers[0])
		xyz.Y, _ = strconv.Atoi(numbers[1])
		xyz.Z, _ = strconv.Atoi(numbers[2])

		boxes = append(boxes, box{xyz: xyz})
	}

	distances := []distance{}
	for b1 := 0; b1 < len(boxes); b1++ {
		box1 := boxes[b1]

		for b2 := b1 + 1; b2 < len(boxes); b2++ {
			box2 := boxes[b2]
			dist := math.Sqrt(
				math.Pow(float64(box1.xyz.X-box2.xyz.X), 2) + math.Pow(float64(box1.xyz.Y-box2.xyz.Y), 2) + math.Pow(float64(box1.xyz.Z-box2.xyz.Z), 2),
			)
			distances = append(distances, distance{dist: dist, box1: box1, box2: box2})
		}
	}

	sort.Slice(distances, func(i, j int) bool {
		return distances[i].dist < distances[j].dist
	})

	fmt.Println(len(distances))

	circuit := 1
	circuits := map[box]int{}

	for _, d := range distances[:1000] {
		c1 := circuits[d.box1]
		c2 := circuits[d.box2]
		if c1 != 0 && c2 != 0 && c1 != c2 {
			for box, circuit := range circuits {
				if circuit == c2 {
					circuits[box] = c1
				}
			}
		}
		if c1 := circuits[d.box1]; c1 != 0 {
			circuits[d.box2] = c1
		} else if c2 := circuits[d.box2]; c2 != 0 {
			circuits[d.box1] = c2
		} else {
			circuits[d.box1] = circuit
			circuits[d.box2] = circuit
			circuit++
		}
	}

	type result struct {
		circuit int
		count   int
	}

	circuitCount := map[int]result{}
	for _, c := range circuits {
		cr := circuitCount[c]
		cr.circuit = c
		cr.count++
		circuitCount[c] = cr
	}

	circuitResults := mapValues(circuitCount)
	sort.Slice(circuitResults, func(i, j int) bool {
		return circuitResults[i].count > circuitResults[j].count
	})

	total := 1
	for i := 0; i < 3; i++ {
		fmt.Println(circuitResults[i].count)
		total *= circuitResults[i].count
	}
	fmt.Println(total)
}

func part2(data string) {
	boxes := []box{}

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		numbers := strings.Split(line, ",")

		xyz := XYZ{}
		xyz.X, _ = strconv.Atoi(numbers[0])
		xyz.Y, _ = strconv.Atoi(numbers[1])
		xyz.Z, _ = strconv.Atoi(numbers[2])

		boxes = append(boxes, box{xyz: xyz})
	}

	distances := []distance{}
	for b1 := 0; b1 < len(boxes); b1++ {
		box1 := boxes[b1]

		for b2 := b1 + 1; b2 < len(boxes); b2++ {
			box2 := boxes[b2]
			dist := math.Sqrt(
				math.Pow(float64(box1.xyz.X-box2.xyz.X), 2) + math.Pow(float64(box1.xyz.Y-box2.xyz.Y), 2) + math.Pow(float64(box1.xyz.Z-box2.xyz.Z), 2),
			)
			distances = append(distances, distance{dist: dist, box1: box1, box2: box2})
		}
	}

	sort.Slice(distances, func(i, j int) bool {
		return distances[i].dist < distances[j].dist
	})

	circuit := 1
	circuits := map[box]int{}

	for _, d := range distances {
		c1 := circuits[d.box1]
		c2 := circuits[d.box2]
		if c1 != 0 && c2 != 0 && c1 != c2 {
			for box, circuit := range circuits {
				if circuit == c2 {
					circuits[box] = c1
				}
			}
		}
		if c1 := circuits[d.box1]; c1 != 0 {
			circuits[d.box2] = c1
		} else if c2 := circuits[d.box2]; c2 != 0 {
			circuits[d.box1] = c2
		} else {
			circuits[d.box1] = circuit
			circuits[d.box2] = circuit
			circuit++
		}
		circuitCount := map[int]int{}
		lastCircuit := 0
		for _, c := range circuits {
			circuitCount[c]++
			lastCircuit = c
		}
		if len(circuitCount) == 1 && circuitCount[lastCircuit] == len(boxes) {
			fmt.Println(d.box1.xyz.X * d.box2.xyz.X)
			break
		}
	}

}

func mapValues[M ~map[K]V, K comparable, V any](m M) []V {
	r := make([]V, 0, len(m))
	for _, v := range m {
		r = append(r, v)
	}
	return r
}

/*
func part1(data string) {
	boxes := []box{}

	for _, line := range strings.Split(data, "\n") {
		if len(line) == 0 {
			continue
		}

		numbers := strings.Split(line, ",")

		xyz := XYZ{}
		xyz.X, _ = strconv.Atoi(numbers[0])
		xyz.Y, _ = strconv.Atoi(numbers[1])
		xyz.Z, _ = strconv.Atoi(numbers[2])

		boxes = append(boxes, box{xyz: xyz})
	}

	circuit := 1
	for b1 := 0; b1 < len(boxes); b1++ {
		box1 := boxes[b1]

		var (
			closest int
			dist    = -1
		)

		for b2 := b1 + 1; b2 < len(boxes); b2++ {
			box2 := boxes[b2]
			d := math.Sqrt(
				math.Pow(float64(box1.X-box2.X), 2) + math.Pow(float64(box1.Y-box2.Y), 2) + math.Pow(float64(box1.Z-box2.Z), 2),
			)
			if dist < d || dist == -1 {
				dist = d
				closest = b2
			}
		}

		if boxes[b1].circuit != 0 {
			boxes[b2].circuit = boxes[b1].circuit
		} else if boxes[b12].circuit != 0 {
			boxes[b1].circuit = boxes[b2].circuit
		} else {
			boxes[b1].circuit = circuit
			boxes[b2].circuit = circuit
			circuit += 1
		}

	}
}
*/
