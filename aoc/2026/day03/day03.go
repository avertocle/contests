package day03

import (
	"fmt"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
)

const DirPath = "../2026/day03"

var gInput [][]byte
var TREE byte = '#'

func SolveP1() string {
	ans := countSquares(gInput, 0, 0)
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	ans := 0
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

/***** P2 Functions *****/

/***** Common Functions *****/

func countSquares(grid [][]byte, tlr, tlc int) int {
	count := 0
	for r, row := range grid {
		for c, cell := range row {
			if cell == TREE {
				nextTrees := findNextTreesToRight(row, c)
				for _, nextTree := range nextTrees {
					dist := nextTree - c
					errz.HardAssert(dist > 0, "no tree to the right | parameters | r: %v, c: %v", r, c)
					if checkSquarePresence(grid, r, c, dist) {
						count++
					}
				}
			}
		}
	}
	return count
}

func checkSquarePresence(grid [][]byte, tlr, tlc, dist int) bool {
	errz.HardAssert(tlc+dist < len(grid[0]), "horzizontal distance out of bounds | parameters | tlr: %v, tlc: %v, dist: %v", tlr, tlc, dist)
	if tlr+dist >= len(grid) {
		return false
	}
	return grid[tlr+dist][tlc] == TREE &&
		grid[tlr][tlc+dist] == TREE &&
		grid[tlr+dist][tlc+dist] == TREE
}

func findNextTreesToRight(line []byte, idx int) []int {
	nextTrees := make([]int, 0)
	for i := idx + 1; i < len(line); i++ {
		if line[i] == TREE {
			nextTrees = append(nextTrees, i)
		}
	}
	return nextTrees
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = iutils.ExtractByte2DFromString1D(lines, "", nil, 0)
}
