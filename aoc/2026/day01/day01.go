package day01

import (
	"fmt"
	"slices"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
	"github.com/avertocle/contests/io/mapz"
)

const DirPath = "../2026/day01"

var gInput []int

func SolveP1() string {
	ans := 1
	trackers := makeTrackersSortedDesc()
	for i := range 3 {
		ans *= trackers[i].id
	}
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	ans := 1
	trackers := makeTrackersSortedDesc()
	tlen := len(trackers)
	for i := range 3 {
		ans *= trackers[tlen-i-1].id
	}
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

/***** P2 Functions *****/

/***** Common Functions *****/

func makeTrackersSortedDesc() []*Tracker {
	m := make(map[int]int)
	for _, v := range gInput {
		mapz.IncValue(m, v, 1, 0)
	}
	trackers := make([]*Tracker, 0)
	for k, v := range m {
		trackers = append(trackers, &Tracker{id: k, count: v})
	}
	slices.SortFunc(trackers, func(a, b *Tracker) int {
		return b.count - a.count
	})
	return trackers
}

type Tracker struct {
	id    int
	count int
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = iutils.ExtractInt1DFromString1D(lines, " ", 0, -1)
	fmt.Println(gInput)
}
