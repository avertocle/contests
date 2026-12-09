package day06

import (
	"fmt"
	"strings"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
	"github.com/avertocle/contests/io/numz"
)

const DirPath = "../2026/day06"

var gInput map[int][]int
var gCorners []int

func SolveP1() string {
	sdMaps := shortestDistFromCorners()
	ans := findMiddleNode(sdMaps)
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	// target, coords := 7, [][]int{{11, 20}, {10, 22}, {12, 20}}
	target, coords := 1318, [][]int{{47, 30}, {29, 59}, {56, 35}}
	dists := findShortestDistP2(target)
	fmt.Printf("corners: %v\n", gCorners)
	fmt.Printf("dists: %+v\n", dists)
	loc := triangulate(coords, dists)
	ans := fmt.Sprintf("%v,%v", loc[0], loc[1])
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

func findMiddleNode(sdMaps []map[int]int) int {
	for id, _ := range gInput {
		d1 := sdMaps[0][id]
		d2 := sdMaps[1][id]
		d3 := sdMaps[2][id]
		d4 := sdMaps[3][id]
		// fmt.Printf("id: %v, d1: %v, d2: %v, d3: %v, d4: %v\n", id, d1, d2, d3, d4)
		if d1 == d2 && d2 == d3 && d3 == d4 {
			return id
		}
	}
	return -1
}

func shortestDistFromCorners() []map[int]int {
	sdMaps := make([]map[int]int, 0)
	for _, corner := range gCorners {
		sdMap := make(map[int]int)
		sdMap[corner] = 0
		queue := []int{corner}
		markShortestDist(queue, sdMap)
		sdMaps = append(sdMaps, sdMap)
	}
	return sdMaps
}

func markShortestDist(queue []int, sdMap map[int]int) {
	if len(queue) == 0 {
		return
	}
	cur := queue[0]
	queue = queue[1:]
	unbrs := getUnmarkedNbrs(cur, sdMap)
	for _, nbr := range unbrs {
		sdMap[nbr] = sdMap[cur] + 1
		queue = append(queue, nbr)
	}
	markShortestDist(queue, sdMap)
}

func getUnmarkedNbrs(cur int, sdMap map[int]int) []int {
	nbrs := gInput[cur]
	uNbrs := make([]int, 0)
	for _, nbr := range nbrs {
		if _, ok := sdMap[nbr]; !ok {
			uNbrs = append(uNbrs, nbr)
		}
	}
	return uNbrs
}

/***** P2 Functions *****/

// doesn't work, solved by trying all possible combinations
func triangulate(coords [][]int, dists []int) []int {
	/*
				Method
		Rotate. For each known point, compute ui = xi + yi and vi = xi − yi.
		Build candidate lines.
		U-candidates: ui ± di for i = 1..3, which gives 6 values.
		V-candidates: vi ± di for i = 1..3, which gives 6 values.
		Try all pairs. That's 6 × 6 = 36 (u, v) combinations. Skip any where u + v is odd.
		Convert back. x = (u+v)/2, y = (u−v)/2.
		Check whether |x−xi| + |y−yi| == di for all three i.
		Check. Return the candidate that satisfies all three Manhattan distances. Because the answer is unique, exactly one will pass.
	*/

	x1, y1 := coords[0][0], coords[0][1]
	x2, y2 := coords[1][0], coords[1][1]
	x3, y3 := coords[2][0], coords[2][1]
	d1, d2, d3 := dists[0], dists[1], dists[2]

	u1 := x1 + y1
	u2 := x2 + y2
	u3 := x3 + y3
	v1 := x1 - y1
	v2 := x2 - y2
	v3 := x3 - y3

	uCandidates := []int{u1 - d1, u2 - d2, u3 - d3, u1 + d1, u2 + d2, u3 + d3}
	vCandidates := []int{v1 - d1, v2 - d2, v3 - d3, v1 + d1, v2 + d2, v3 + d3}
	// fmt.Printf("uCandidates: %+v\n", uCandidates)
	// fmt.Printf("vCandidates: %+v\n", vCandidates)
	for _, u := range uCandidates {
		for _, v := range vCandidates {
			if (u+v)%2 != 0 || (u-v)%2 != 0 {
				continue
			}
			x := (u + v) / 2
			y := (u - v) / 2
			if numz.Abs(x1-x)+numz.Abs(y1-y) != d1 ||
				numz.Abs(x2-x)+numz.Abs(y2-y) != d2 ||
				numz.Abs(x3-x)+numz.Abs(y3-y) != d3 {
				continue
			}
			fmt.Printf("x: %v, y: %v\n", x, y)
			// return []int{x, y}
		}
	}
	return []int{-1, -1}
}

func findShortestDistP2(target int) []int {
	dsts := []int{1, 2, 3}
	dists := []int{0, 0, 0}
	for _, dst := range dsts {
		queue := []int{target}
		sdMap := make(map[int]int)
		sdMap[target] = 0
		markShortestDist(queue, sdMap)
		dists[dst-1] = sdMap[dst]
	}
	return dists
}

/***** Common Functions *****/

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	rawCons := make([][]int, 0)
	gInput = make(map[int][]int)
	gCorners = make([]int, 0)
	for _, line := range lines {
		line = strings.ReplaceAll(line, "-", ",")
		tokens := iutils.ExtractInt1DFromString0D(line, ",", 0)
		rawCons = append(rawCons, tokens)
		for _, t := range tokens {
			gInput[t] = make([]int, 0)
		}
	}
	for _, rc := range rawCons {
		src := rc[0]
		cons := rc[1:]
		gInput[src] = append(gInput[src], cons...)
		// assumes one connection will be encountered only once
		for _, c := range cons {
			gInput[c] = append(gInput[c], src)
		}
	}
	for k, v := range gInput {
		if len(v) == 2 {
			gCorners = append(gCorners, k)
		}
	}
	// fmt.Printf("gInput: %+v\n", gInput)
	// fmt.Printf("gCorners: %+v\n", gCorners)
}
