package main

import (
	_ "embed"
	"fmt"
	"sort"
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
	part1(sample)
	//part1(sample2)
	// part1(input)
}

func part1(data string) {
	lines := strings.Split(strings.TrimSpace(data), "\n")

	dirs := map[string][2]int{
		"east":  {1, 0},
		"west":  {-1, 0},
		"south": {0, 1},
		"north": {0, -1},
	}

	// Y := len(lines)
	// X := len(lines[0])

	startX, startY := 0, 0
	endX, endY := 0, 0

	for y, line := range lines {
		for x, ch := range line {
			switch ch {
			case 'E':
				endX, endY = x, y
			case 'S':
				startX, startY = x, y
			}
		}
	}

	type job struct {
		x, y, score int
		dir         string
		path        []string
	}

	Q := []job{
		{startX, startY, 0, "east", []string{}},
	}

	type key struct {
		x, y int
		dir  string
	}
	seen := map[key]bool{}

	lowest := -1
	uniq := map[string]bool{}

	for {
		sort.Slice(Q, func(i, j int) bool {
			return Q[i].score < Q[j].score
		})

		if len(Q) == 0 {
			break
		}
		q := Q[0]
		Q = Q[1:]

		k := key{q.x, q.y, q.dir}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = true

		if endX == q.x && endY == q.y {
			if lowest == -1 {
				lowest = q.score
				fmt.Println(q.score)
			} else if lowest != q.score {
				break
			} else {
				fmt.Println("found another")
			}
			for _, p := range q.path {
				uniq[p] = true
			}
		}
		if lines[q.y][q.x] == '#' {
			continue
		}

		d := dirs[q.dir]
		Q = append(Q, job{x: q.x + d[0], y: q.y + d[1], score: q.score + 1, dir: q.dir, path: copyPath(q.path, fmt.Sprintf("%v.%v", q.y, q.x))})
		switch q.dir {
		case "east", "west":
			Q = append(Q, job{x: q.x, y: q.y, score: q.score + 1000, dir: "north", path: q.path})
			Q = append(Q, job{x: q.x, y: q.y, score: q.score + 1000, dir: "south", path: q.path})
		case "north", "south":
			Q = append(Q, job{x: q.x, y: q.y, score: q.score + 1000, dir: "east", path: q.path})
			Q = append(Q, job{x: q.x, y: q.y, score: q.score + 1000, dir: "west", path: q.path})
		}
	}
	fmt.Println(len(uniq))
}

func copyPath(path []string, n string) []string {
	npath := make([]string, len(path))
	copy(npath, path)
	npath = append(npath, n)
	return npath
}
