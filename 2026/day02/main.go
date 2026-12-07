package main

import (
	_ "embed"
	"fmt"
	"strings"
)

var (
	//go:embed input1
	input1 string

	waypoints_ = []byte("roygbv")
	waypoints  = map[string]int{}
)

func main() {
	for i, ch := range waypoints_ {
		waypoints[string(ch)] = i
	}
	/*
		part1("obbvb")
		part1("roygbv")
		part1("vbgyor")
		part1("vvvvvv")
	*/
	part1(strings.TrimSpace(input1))
	/*
		part2("rybryb")
		part2("vrvbvg")
		part2("groovyyoyo")
		part2("roygbvroygbvroygbv")
	*/
	part2(strings.TrimSpace(input1))
}

func distanceBetweenWaypoints(wp1, wp2 string) int {
	var dist int
	if wp1 == wp2 {
		dist = 6
	} else {
		dist = waypoints[wp2] - waypoints[wp1]
		if dist < 0 {
			dist = 6 + dist
		}
	}
	return dist
}

func part1(data string) {
	total := 0

	curWP := "r"
	for _, ch := range data {
		wp := string(ch)
		total += distanceBetweenWaypoints(curWP, wp)
		curWP = wp
	}

	fmt.Println(total)
}

func part2(data string) {
	total := 0

	curWP := "r"
	seen := map[int]struct{}{} // seen in data

	for len(seen) < len(data) {
		highestDist, highestI, highestWP := 0, 0, ""
		for i, ch := range data {
			if _, ok := seen[i]; ok {
				continue
			}

			wp := string(ch)
			dist := distanceBetweenWaypoints(curWP, wp)
			if dist > highestDist {
				highestDist = dist
				highestI = i
				highestWP = wp
			}
		}

		seen[highestI] = struct{}{}
		total += highestDist
		curWP = highestWP
	}

	fmt.Println(total)
}
