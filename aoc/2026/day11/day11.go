package day11

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/iutils"
)

const DirPath = "../2026/day11"

var gInput []*prog

func SolveP1() string {
	ans := int64(2026)
	for _, p := range gInput {
		ans = p.eval(ans)
	}
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	ans := 0
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

/***** P2 Functions *****/

/***** Common Functions *****/

const (
	ADD = 1
	SUB = 2
	LT  = 3
	GT  = 4
)

type prog struct {
	op     int
	val    int64
	sign   int
	iffOp  int
	iffVal int64
}

func (p *prog) eval(acc int64) int64 {
	if !p.evalConditional(acc) {
		return acc
	}
	switch p.op {
	case ADD:
		return int64(p.sign) * (acc + p.val)
	case SUB:
		return int64(p.sign) * (acc - p.val)
	default:
		errz.HardAssert(false, "invalid operator | %v", p.op)
		return 0
	}
}

func (p *prog) evalConditional(acc int64) bool {
	switch p.iffOp {
	case 0:
		return true
	case GT:
		return acc > p.iffVal
	case LT:
		return acc < p.iffVal
	default:
		errz.HardAssert(false, "invalid operator | %v", p.iffOp)
		return false
	}
}

func (p *prog) String() string {
	return fmt.Sprintf("op: %v, val: %v, sign: %v, iffOp: %v, iffVal: %v", p.op, p.val, p.sign, p.iffOp, p.iffVal)
}

func newProg(str string) *prog {
	tokens := strings.Split(str, " ")
	errz.HardAssert(len(tokens) == 5 || len(tokens) == 9, "invalid number of tokens | %v | %v", str, len(tokens))

	p := &prog{}
	var err error

	// parse operator
	if tokens[3] == "+" {
		p.op = ADD
	} else if tokens[3] == "-" {
		p.op = SUB
	} else {
		errz.HardAssert(false, "invalid operator | %v", tokens[3])
	}

	// parse operands
	if tokens[2] == "acc" {
		p.sign = 1
		p.val, err = strconv.ParseInt(tokens[4], 10, 64)
		errz.HardAssert(err == nil, "invalid value | %v", tokens[4])
	} else if tokens[4] == "acc" {
		p.sign = -1
		p.val, err = strconv.ParseInt(tokens[2], 10, 64)
		errz.HardAssert(err == nil, "invalid value | %v", tokens[4])
		errz.HardAssert(p.op == SUB, "invalid value | %v", p.op)
	} else {
		errz.HardAssert(false, "invalid value | %v %v", tokens[2], tokens[4])
	}

	// parse conditional
	if len(tokens) == 9 {
		errz.HardAssert(tokens[5] == "if" && tokens[6] == "acc", "invalid conditional : %v | %v | %v", str, tokens[5], tokens[6])
		if tokens[7] == ">" {
			p.iffOp = GT
		} else if tokens[7] == "<" {
			p.iffOp = LT
		} else {
			errz.HardAssert(false, "invalid operator | %v", tokens[7])
		}
		p.iffVal, err = strconv.ParseInt(tokens[8], 10, 64)
		errz.HardAssert(err == nil, "invalid value | %v", tokens[8])
	}

	return p
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = make([]*prog, 0)
	for _, line := range lines {
		gInput = append(gInput, newProg(line))
	}
}
