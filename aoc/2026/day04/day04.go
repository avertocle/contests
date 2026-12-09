package day04

import (
	"fmt"
	"strings"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
)

const DirPath = "../2026/day04"

var gInput []string
var seeds = "roygbv"

func SolveP1() string {
	ans := 0

	// for _, target := range gInput {
	// 	insCtr := check([]string{""}, target)
	// 	// fmt.Println(target, insCtr)
	// 	ans += insCtr
	// }
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	target := strings.Join(gInput, "")
	ans := check([]string{""}, target)
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

func check(chunks []string, target string) int {
	fmt.Printf("%v-", len(chunks[0]))
	nextChar := string(target[len(chunks[0])])
	allNextChunks := make([]string, 0)
	for _, c := range chunks {
		nextChunks := getNextChunks(c, nextChar)
		allNextChunks = append(allNextChunks, nextChunks...)
		// fmt.Println("next chunks = ", nextChunks)
		if insCtr := repeatAndMatchAll(nextChunks, target); insCtr > 0 {
			return insCtr
		}
	}
	return check(allNextChunks, target)
}

func getNextChunks(currChunk string, nextChar string) []string {
	nextChunks := make([]string, 0)
	if nextChar == "?" {
		for _, c := range seeds {
			nextChunks = append(nextChunks, currChunk+string(c))
		}
	} else {
		nextChunks = append(nextChunks, currChunk+nextChar)
	}
	return nextChunks
}

func repeatAndMatchAll(chunks []string, target string) int {
	for _, chunk := range chunks {
		ok := repeatAndMatch(chunk, target)
		// fmt.Println(chunk, target, ok)
		if ok {
			return len(chunk)
		}
	}
	return -1
}

func repeatAndMatch(chunk, target string) bool {
	n := len(target)/len(chunk) + 1
	source := strings.Repeat(chunk, n)
	for i, c := range target {
		if string(c) != "?" && string(source[i]) != string(c) {
			return false
		}
	}
	return true
}

/***** P2 Functions *****/

/***** Common Functions *****/

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = lines
}
