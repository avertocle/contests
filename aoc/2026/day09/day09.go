package day09

import (
	"fmt"

	"github.com/avertocle/contests/io/bytez"
	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
)

const DirPath = "../2026/day09"

var gInput [][]byte
var gInputRows int
var gInputCols int
var gPrintTimeMap map[byte]int

func SolveP1() string {
	grid := bytez.Copy2D(gInput)
	solver(grid)
	// bytez.PPrint2D(grid)
	ans := calcPrintTime(grid)
	return fmt.Sprintf("%d", ans)
}

func SolveP2() string {
	ans := 0
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

func calcPrintTime(grid [][]byte) int64 {
	time := int64(0)
	for r := 0; r < gInputRows; r++ {
		for c := 0; c < gInputCols; c++ {
			trace := grid[r][c]
			basePrintTime := gPrintTimeMap[trace]
			posFactor := (r + 1) + ((c) * 1000)
			printTime := basePrintTime * posFactor
			// fmt.Printf("%v - %v %v %v\n", string(trace), basePrintTime, posFactor, printTime)
			time += int64(printTime)
		}
	}
	return time
}

func solver(grid [][]byte) {
	for {
		// fmt.Println("solverSinglePass")
		if changedCount := solverSinglePass(grid); changedCount == 0 {
			break
		}
	}
}

func solverSinglePass(grid [][]byte) int {
	changedCount := 0
	for r := 0; r < gInputRows; r++ {
		for c := 0; c < gInputCols; c++ {
			if grid[r][c] == '.' {
				if deduction := deduce(grid, r, c); deduction != 0 {
					grid[r][c] = deduction
					changedCount++
				}
			}
		}
	}
	return changedCount
}

/***** P2 Functions *****/

/***** Common Functions *****/
const (
	OPEN = iota
	CLOSED
	UNKNOWN
)

func deduce(grid [][]byte, x, y int) byte {
	nbrStatesTBLR, closedCount := getNbrStates(grid, x, y)
	topState := nbrStatesTBLR[0]
	bottomState := nbrStatesTBLR[1]
	leftState := nbrStatesTBLR[2]
	rightState := nbrStatesTBLR[3]
	switch closedCount {
	case 0, 1:
		if bottomState == OPEN && rightState == OPEN {
			return 'F'
		}
		if leftState == OPEN && rightState == OPEN {
			return '-'
		}
		if bottomState == OPEN && leftState == OPEN {
			return '7'
		}
		if topState == OPEN && rightState == OPEN {
			return 'L'
		}
		if topState == OPEN && bottomState == OPEN {
			return '|'
		}
		if leftState == OPEN && topState == OPEN {
			return 'J'
		}
	case 3, 4:
		return '#'
	case 2:
		if topState == CLOSED && leftState == CLOSED {
			return 'F'
		}
		if topState == CLOSED && bottomState == CLOSED {
			return '-'
		}
		if topState == CLOSED && rightState == CLOSED {
			return '7'
		}
		if leftState == CLOSED && bottomState == CLOSED {
			return 'L'
		}
		if leftState == CLOSED && rightState == CLOSED {
			return '|'
		}
		if bottomState == CLOSED && rightState == CLOSED {
			return 'J'
		}
	default:
		errz.HardAssert(false, "invalid statescape: %v, closedCount: %v", nbrStatesTBLR, closedCount)
	}
	return 0
}

func getNbrStates(grid [][]byte, x, y int) ([]int, int) {
	nbrStatesTBLR := []int{getTopNbrState(grid, x, y),
		getBottomNbrState(grid, x, y),
		getLeftNbrState(grid, x, y),
		getRightNbrState(grid, x, y)}
	closedCount := 0
	for _, state := range nbrStatesTBLR {
		if state == CLOSED {
			closedCount++
		}
	}
	return nbrStatesTBLR, closedCount

}

func getTopNbrState(grid [][]byte, x, y int) int {
	if x-1 < 0 {
		return CLOSED
	}
	trace := grid[x-1][y]
	switch trace {
	case '.':
		return UNKNOWN
	case '|', '7', 'F':
		return OPEN
	case '-', '#', 'L', 'J':
		return CLOSED
	default:
		errz.HardAssert(false, "invalid trace: %v", trace)
		return 0
	}
}
func getBottomNbrState(grid [][]byte, x, y int) int {
	if x+1 >= gInputRows {
		return CLOSED
	}
	trace := grid[x+1][y]
	switch trace {
	case '.':
		return UNKNOWN
	case '|', 'L', 'J':
		return OPEN
	case '-', '#', 'F', '7':
		return CLOSED
	default:
		errz.HardAssert(false, "invalid trace: %v", trace)
		return 0
	}
}
func getLeftNbrState(grid [][]byte, x, y int) int {
	if y-1 < 0 {
		return CLOSED
	}
	trace := grid[x][y-1]
	switch trace {
	case '.':
		return UNKNOWN
	case '-', 'F', 'L':
		return OPEN
	case '|', '#', 'J', '7':
		return CLOSED
	default:
		errz.HardAssert(false, "invalid trace: %v", trace)
		return 0
	}
}
func getRightNbrState(grid [][]byte, x, y int) int {
	if y+1 >= gInputCols {
		return CLOSED
	}
	trace := grid[x][y+1]
	switch trace {
	case '.':
		return UNKNOWN
	case '-', 'J', '7':
		return OPEN
	case '|', '#', 'F', 'L':
		return CLOSED
	default:
		errz.HardAssert(false, "invalid trace: %v", trace)
		return 0
	}
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = iutils.ExtractByte2DFromString1D(lines, "", nil, 0)
	gInputRows = len(gInput)
	gInputCols = len(gInput[0])
	gPrintTimeMap = map[byte]int{
		'#': 0,
		'.': 0,
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
}
