package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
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
	//part1(inputTest)
	//part1(input)
	part2(inputTest)
	part2(input)
}

func part1(data string) {
	total := 0
	for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
		parts := strings.Split(line, " ")

		target := 0
		for i, c := range parts[0][1 : len(parts[0])-1] {
			if c == '#' {
				target += pow2Int(i)
			}
		}

		var (
			buttons []int
		)

		for _, part := range parts[1:] {
			if part[0] == '(' {
				var button int
				pSplit := strings.Split(part[1:len(part)-1], ",")
				for _, p := range pSplit {
					num, _ := strconv.Atoi(p)
					button += pow2Int(num)
				}
				buttons = append(buttons, button)
			}
		}

		total += solve(target, buttons)[0].turns
	}
	fmt.Println(total)
}

func part2(data string) {
	total := 0
	for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
		parts := strings.Split(line, " ")

		var (
			buttons       []int
			buttonsPushed [][]int
			target        int
			powers        []int
		)

		for _, part := range parts[1:] {
			switch part[0] {
			case '(':
				var (
					button int
					bps    []int
				)
				pSplit := strings.Split(part[1:len(part)-1], ",")
				for _, p := range pSplit {
					num, _ := strconv.Atoi(p)
					button += pow2Int(num)
					bps = append(bps, num)
				}
				buttons = append(buttons, button)
				buttonsPushed = append(buttonsPushed, bps)
			case '{':
				pSplit := strings.Split(part[1:len(part)-1], ",")
				for i, p := range pSplit {
					num, _ := strconv.Atoi(p)
					if num&1 == 1 {
						target += pow2Int(i)
					}
					powers = append(powers, num)
				}
			}
		}
		fmt.Println(line)
		matches := solve(target, buttons)
		minTurns := 0
		for _, m := range matches {
			turns := solve2(m.buttons, buttonsPushed, powers)
			if minTurns == 0 {
				fmt.Println(turns, m)
				minTurns = turns
			} else if turns > 0 {
				fmt.Println(turns, m)
				minTurns = min(minTurns, turns)
			}
		}
		total += minTurns
	}
	fmt.Println(total)
}

type result struct {
	turns   int
	buttons map[int]int // Index of buttons pushed and amount
}

func solve(target int, buttons []int) []result {
	var scores []result
	for a := 0; a < pow2Int(len(buttons)); a++ {
		an := 0
		aScore := 0
		buttonsPushed := map[int]int{}
		for i, b := range buttons {
			if (a>>i)%2 == 1 {
				an ^= b
				aScore += 1
				buttonsPushed[i]++
			}
			if an == target {
				seen := false
				for _, s := range scores {
					if len(s.buttons) == len(buttonsPushed) {
						same := true
						for b := range buttonsPushed {
							if _, ok := s.buttons[b]; !ok {
								same = false
								break
							}
						}
						if same {
							seen = true
							break
						}
					}
				}
				if !seen {
					scores = append(scores, result{aScore, buttonsPushed})
					break
				}
			}
		}
	}
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].turns < scores[j].turns
	})
	return scores
}

func solve2(buttonSpace map[int]int, buttons [][]int, powers []int) int {
	type job struct {
		buttonIndex int
		powers      []int
		turns       int
	}
	startingPowers := make([]int, len(powers))
	powersZero := make([]int, len(powers))
	for pi := range startingPowers {
		startingPowers[pi] = powers[pi]
		powersZero[pi] = 0
	}
	for bi := range buttonSpace {
		for _, b := range buttons[bi] {
			startingPowers[b]--
		}
	}
	fmt.Println("ccccccccccc", buttonSpace, startingPowers)
	for _, p := range startingPowers {
		if p <= 0 {
			return 0
		}
		if p&1 == 1 {
			return 0
		}
	}
	fmt.Println("aaaaaaa", buttonSpace, powers, startingPowers)

	amt := 0
	for {
		canContinue := true
		nsps := slices.Clone(startingPowers)
		for pi, p := range nsps {
			np := p / 2
			nsps[pi] = np
			if np&1 == 1 {
				canContinue = false
			}
		}
		if !canContinue {
			break
		}
		startingPowers = nsps
		amt++
	}
	fmt.Println("eeeeeeeeeeeeeeeeee", amt, startingPowers)

	newJob := func(bi int) job {
		return job{bi, slices.Clone(startingPowers), 0}
	}

	var jobs []job
	for bi := range buttonSpace {
		jobs = append(jobs, newJob(bi))
	}
	seen := map[string]bool{}
	for {
		if len(jobs) == 0 {
			break
		}

		sort.Slice(jobs, func(i, j int) bool {
			return jobs[i].turns < jobs[j].turns
		})

		j := jobs[0]
		// fmt.Println(j)
		jobs = jobs[1:]
		if slices.Equal(j.powers, powersZero) {
			return (j.turns * (amt + 1)) + len(buttonSpace)
		}

		invalid := false
		for _, p := range j.powers {
			if p < 0 {
				invalid = true
				break
			}

		}
		if invalid {
			continue
		}

		// key := fmt.Sprintf("%s.%d", j.state, j.curWiringIndex)
		key := fmt.Sprintf("%d..", j.buttonIndex)
		for _, p := range j.powers {
			key = key + "," + strconv.Itoa(p)
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = true

		j.turns++
		for _, b := range buttons[j.buttonIndex] {
			j.powers[b]--
		}

		jPowers := j.powers
		for bi := range buttonSpace {
			j.buttonIndex = bi
			j.powers = slices.Clone(jPowers)
			jobs = append(jobs, j)
		}
	}
	return 0
}

func pow2Int(v int) int {
	return int(math.Pow(2, float64(v)))
}

func part1Old(data string) {
	total := 0
	for i, line := range strings.Split(strings.TrimSpace(data), "\n") {
		parts := strings.Split(line, " ")

		lookingFor := parts[0][1 : len(parts[0])-1]

		var wirings [][]int
		for _, part := range parts[1:] {
			if part[0] == '(' {
				var wiring []int
				pSplit := strings.Split(part[1:len(part)-1], ",")
				for _, p := range pSplit {
					num, _ := strconv.Atoi(p)
					wiring = append(wiring, num)
				}
				wirings = append(wirings, wiring)
			}
		}

		turns := solve1(lookingFor, wirings)
		fmt.Println(i, lookingFor, wirings, turns)
		total += turns
	}
	fmt.Println(total)
}

func solve1(lookingFor string, wirings [][]int) int {
	type job struct {
		id             int
		curWiringIndex int
		state          string
		turns          int
	}
	id := 0
	startingState := make([]byte, len(lookingFor))
	for s := range startingState {
		startingState[s] = '.'
	}
	newJob := func(wi int) job {
		defer func() {
			id++
		}()
		return job{id, wi, string(startingState), 0}
	}

	var jobs []job
	for wi := range wirings {
		jobs = append(jobs, newJob(wi))
	}
	seen := map[string]bool{}
	for {
		if len(jobs) == 0 {
			break
		}

		sort.Slice(jobs, func(i, j int) bool {
			return jobs[i].turns < jobs[j].turns
		})

		j := jobs[0]
		if j.turns > 0 && j.state == lookingFor {
			return j.turns
		}
		jobs = jobs[1:]

		key := fmt.Sprintf("%s.%d", j.state, j.curWiringIndex)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = true

		j.turns++
		state := []byte(j.state)
		for _, w := range wirings[j.curWiringIndex] {
			if state[w] == '#' {
				state[w] = '.'
			} else {
				state[w] = '#'
			}
		}
		j.state = string(state)

		for wi := range wirings {
			j.curWiringIndex = wi
			jobs = append(jobs, j)
		}
	}
	panic("should not get here")
}
