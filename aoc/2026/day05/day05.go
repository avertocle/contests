package day05

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
	"github.com/avertocle/contests/io/mapz"
)

const DirPath = "../2026/day05"

var gInput []*op

func SolveP1() string {
	ans := 0
	m := map[int]bool{0: true}
	searchInfinity([]int{0}, m, 0, 3, math.MaxInt32)
	fmt.Println(mapz.Keys(m))
	for val := range m {
		ans += val
	}
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	ans := 0
	m := map[int]bool{0: true}
	searchInfinity([]int{0}, m, 0, math.MaxInt32, 9999)
	for val := range m {
		ans += val
	}
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

/***** P2 Functions *****/

/***** Common Functions *****/

func searchInfinity(queue []int, m map[int]bool, depth, maxDepth, evalCutoff int) {
	if len(queue) == 0 || depth >= maxDepth {
		return
	}
	newQueue := []int{}
	for _, curVal := range queue {
		for _, op := range gInput {
			newVal := op.eval(curVal, evalCutoff)
			if _, ok := m[newVal]; !ok {
				m[newVal] = true
				newQueue = append(newQueue, newVal)
			}
		}
	}
	searchInfinity(newQueue, m, depth+1, maxDepth, evalCutoff)
}

/***** Types *****/

const (
	VAL = iota
	MUL
	DIV
	REP
	OCT
	BKS
)

type op struct {
	val   int
	otype int
	val2  int
}

func (o *op) Str() string {
	return fmt.Sprintf("%v %v %v", o.otype, o.val, o.val2)
}

func (o *op) eval(cur int, evalCutoff int) int {
	newVal := 0
	var err error
	switch o.otype {
	case VAL:
		newVal = (cur * 10) + o.val
	case MUL:
		newVal = cur * o.val
	case DIV:
		newVal = cur / o.val
	case REP:
		newStr := strings.ReplaceAll(fmt.Sprintf("%v", cur), fmt.Sprintf("%v", o.val), fmt.Sprintf("%v", o.val2))
		newVal, err = strconv.Atoi(newStr)
		errz.HardAssert(err == nil, "strconv error | %v", err)
	case OCT:
		octalStr := strconv.FormatInt(int64(cur), 8)
		newVal, err = strconv.Atoi(octalStr)
		errz.HardAssert(err == nil, "strconv error | %v", err)
	case BKS:
		newVal = cur / 10
	}
	if newVal > evalCutoff {
		newVal = cur
	}
	return newVal
}

func newOp(expr string) *op {
	op := &op{
		otype: VAL,
		val:   0,
		val2:  0,
	}
	var err error
	if strings.Contains(expr, "*") {
		op.otype = MUL
		op.val, err = strconv.Atoi(string(expr[2]))
	} else if strings.Contains(expr, "/") {
		op.otype = DIV
		op.val, err = strconv.Atoi(string(expr[2]))
	} else if strings.Contains(expr, "->") {
		op.otype = REP
		op.val, err = strconv.Atoi(string(expr[1]))
		op.val2, err = strconv.Atoi(string(expr[4]))
	} else if strings.Contains(expr, "oct") {
		op.otype = OCT
	} else if strings.Contains(expr, "bksp") {
		op.otype = BKS
	} else {
		op.otype = VAL
		op.val, err = strconv.Atoi(string(expr[1]))
	}
	errz.HardAssert(err == nil, "strconv error | %v", err)
	return op
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = make([]*op, 0)
	opsRaw := strings.Split(lines[0], " ")
	for _, expr := range opsRaw {
		op := newOp(expr)
		gInput = append(gInput, op)
	}
}
