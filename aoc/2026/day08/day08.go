package day08

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
)

const DirPath = "../2026/day08"

var gInputSeed string
var gInputPasswordStart int
var gInputPasswordLength int

func SolveP1() string {
	seed := []byte(gInputSeed)
	seed = algo(seed, 1, gInputPasswordStart+gInputPasswordLength)
	ans := seed[gInputPasswordStart-1 : gInputPasswordStart+gInputPasswordLength-1]
	return fmt.Sprintf("%v", string(ans))
}

func SolveP2() string {
	ans := 0
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

func algo(seed []byte, step, maxLen int) []byte {
	fmt.Println(step, len(seed))
	if len(seed) >= maxLen {
		return seed
	}
	start, end := step-1, step+step-1
	chunk := append([]byte{}, seed[start:end]...)
	slices.Reverse(chunk)
	seed = append(seed, chunk...)
	return algo(seed, step+1, maxLen)
}

/***** P2 Functions *****/
func algo2(seed []byte, step, maxLen int) []byte {
	fmt.Println(step, len(seed))
	if len(seed) >= maxLen {
		return seed
	}
	start, end := step-1, step+step-1
	chunk := append([]byte{}, seed[start:end]...)
	slices.Reverse(chunk)
	seed = append(seed, chunk...)
	return algo(seed, step+1, maxLen)
}

/***** Common Functions *****/

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInputSeed = strings.Split(lines[0], " ")[1]
	gInputPasswordStart, _ = strconv.Atoi(strings.Split(lines[1], " ")[2])
	gInputPasswordLength, _ = strconv.Atoi(strings.Split(lines[2], " ")[2])
}
