package day10

import (
	"fmt"
	"math"

	"github.com/avertocle/contests/io/arrz"
	"github.com/avertocle/contests/io/bytez"
	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
)

const DirPath = "../2026/day10"

var gInput [][][]byte

func SolveP1() string {
	ans := 1
	for _, grid := range gInput {
		minInst := calcSPathAllRobots(grid)
		ans *= minInst
	}
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	ans := 0
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

func calcSPathAllRobots(grid [][]byte) int {
	totDist, gridRows, gridCols := 0, len(grid), len(grid[0])
	robots := bytez.Find2D(grid, byte('@'))
	for _, r := range robots {
		minDist, visited := math.MaxInt, bytez.Init2D(gridRows, gridCols, 0)
		calcSPathOneRobot(grid, r, visited, new(int), &minDist)
		totDist += minDist
	}
	return totDist
}

func calcSPathOneRobot(grid [][]byte, r []int, visited [][]byte, dist *int, minDist *int) {
	if grid[r[0]][r[1]] == 'S' {
		*minDist = min(*minDist, *dist)
		return
	}
	visited[r[0]][r[1]] = 1
	*dist += 1
	validNbrs := findValidNbrs(grid, r, visited)
	for _, nbr := range validNbrs {
		calcSPathOneRobot(grid, nbr, visited, dist, minDist)
	}
	*dist -= 1
	visited[r[0]][r[1]] = 0
}

/***** P2 Functions *****/

/***** Common Functions *****/

func findValidNbrs(grid [][]byte, r []int, visited [][]byte) [][]int {
	nbrs := arrz.Neighbours2D(r)
	criterion1 := arrz.IsValidIndexCriterion2D[byte]
	criterion2 := func(grid [][]byte, c []int) bool {
		val := grid[c[0]][c[1]]
		return (val == '.' || val == 'S') && (visited[c[0]][c[1]] == 0)
	}
	criteria := []arrz.CriterionFunc[byte]{criterion1, criterion2}
	return arrz.GenericSelect2D(grid, nbrs, criteria)
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = make([][][]byte, 0)
	chunks := iutils.BreakByEmptyLineString1D(lines)
	for _, chunk := range chunks {
		gInput = append(gInput, iutils.ExtractByte2DFromString1D(chunk, "", nil, 0))
	}
}
