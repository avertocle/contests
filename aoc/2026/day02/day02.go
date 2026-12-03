package day02

import (
	"fmt"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
	"github.com/avertocle/contests/io/mapz"
)

const DirPath = "../2026/day02"

var gInput []byte
var gPattern []byte = []byte("roygbv")
var gPattern2 []byte = []byte("rvbgyo")

func SolveP1() string {
	distMap := calcAllDistances(gPattern)
	ans := calcTotalDistance(gInput, distMap)
	return fmt.Sprintf("%v", ans)
}

func calcTotalDistance(prog []byte, distMap map[string]int) int {
	ans := 0
	for i := range len(prog) - 1 {
		ans += distMap[key(prog[i], prog[i+1])]
	}
	return ans
}

func SolveP2() string {
	ans := 0
	distMap := calcAllDistances(gPattern)
	ccMap := makeColorCountMap(gInput)
	prog := []byte{}
	for _, v := range gPattern2 {
		if count, ok := ccMap[v]; ok {
			ans += (count - 1) * 6
			prog = append(prog, v)
		}
	}
	fmt.Printf("%v\n", ccMap)
	fmt.Printf("%v\n", string(prog))
	fmt.Printf("%v\n", calcTotalDistance(prog, distMap))
	ans += calcTotalDistance(prog, distMap)
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

/***** P2 Functions *****/
func makeColorCountMap(prog []byte) map[byte]int {
	fmt.Printf("%v\n", string(prog))
	m := make(map[byte]int)
	for _, v := range prog {
		mapz.IncValue(m, v, 1, 0)
	}
	return m
}

/***** Common Functions *****/

func key(i1, i2 byte) string {
	return fmt.Sprintf("%v%v", string(i1), string(i2))
}

func calcAllDistances(pattern []byte) map[string]int {
	m := make(map[string]int)
	for i1, v1 := range pattern {
		for i2, v2 := range pattern {
			dist := i2 - i1
			if dist <= 0 {
				dist += len(pattern)
			}
			m[key(v1, v2)] = dist
		}
	}
	return m
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = []byte(lines[0])
	gInput = append([]byte{gPattern[0]}, gInput...)
}
