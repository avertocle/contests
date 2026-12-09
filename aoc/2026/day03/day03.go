package day03

import (
	"fmt"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
)

const DirPath = "../2026/day03"

var gInput [][]byte
var gInputSize int
var TREE byte = '#'

func SolveP1() string {
	ans := countAllSquares(false)
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	ans := countAllSquares(true)
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

/***** P2 Functions *****/

/***** Common Functions *****/

func countAllSquares(rotationAllowed bool) int {
	count := 0
	for r, row := range gInput {
		for c, val := range row {
			if val == TREE {
				t1 := []int{r, c}
				nextTrees := findNextTreesP2(t1, rotationAllowed)
				for _, t2 := range nextTrees {
					if checkTreeSquarePresence(t1, t2) {
						count++
					}
				}
			}
		}
	}
	return count
}

func findNextTreesP2(tree []int, rotationAllowed bool) [][]int {
	nextTrees := make([][]int, 0)
	for c := tree[1] + 1; c < gInputSize; c++ {
		for r := tree[0]; r < gInputSize; r++ {
			if isTree([]int{r, c}) {
				nextTrees = append(nextTrees, []int{r, c})
			}
			if !rotationAllowed {
				break
			}
		}
	}
	return nextTrees
}

func checkTreeSquarePresence(t1, t2 []int) bool {
	dr, dc := t2[0]-t1[0], t2[1]-t1[1]
	t3 := []int{t2[0] + dc, t2[1] - dr}
	t4 := []int{t3[0] - dr, t3[1] - dc}
	return isTree(t3) && isTree(t4)
}

func isTree(t []int) bool {
	if t[0] < 0 || t[0] >= gInputSize || t[1] < 0 || t[1] >= gInputSize {
		return false
	}
	return gInput[t[0]][t[1]] == TREE
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = iutils.ExtractByte2DFromString1D(lines, "", nil, 0)
	gInputSize = len(gInput)
	errz.HardAssert(len(gInput) == len(gInput[0]), "input is not a square")
}
