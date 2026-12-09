package day05

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
)

const DirPath = "../2026/day05"

var gInput []*op

func SolveP1() string {
	ans := 0
	perms := generatePermsP1()
	m := make(map[int]bool)
	for _, perm := range perms {
		out := eval(perm)
		fmt.Println(perm, out)
		m[out] = true
	}
	for out := range m {
		ans += out
	}
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	ans := 0
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

func eval(opSeq string) int {
	out := 0
	for _, opIdx := range opSeq {
		op := gInput[opIdx-'0'-1]
		out = op.eval(out)
	}
	return out
}

func generatePermsP1() []string {
	// var seeds = []int{1, 2, 3, 4, 5, 6}
	perms := make([]string, 0)
	for i := 0; i < 1000; i++ {
		str := fmt.Sprintf("%v", i)
		if strings.Contains(str, "0") {
			continue
		}
		perms = append(perms, str)
	}
	return perms
}

/***** P2 Functions *****/

/***** Common Functions *****/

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

func (o *op) eval(cur int) int {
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
		fmt.Println(op.Str())
	}
}
