package day07

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/avertocle/contests/io/errz"
	"github.com/avertocle/contests/io/geom"
	"github.com/avertocle/contests/io/iutils"
	"github.com/avertocle/contests/io/stringz"
)

const DirPath = "../2026/day07"

var gInput map[string]*locInst
var gTargetP1 = "SHOVEL"
var gTargetP2 = "HNWMTF"

func SolveP1() string {
	loc := resolveTarget(gTargetP1)
	ans := fmt.Sprintf("%v,%v", loc.X, loc.Y)
	return fmt.Sprintf("%v", ans)
}

func SolveP2() string {
	loc := resolveTarget(gTargetP2)
	ans := fmt.Sprintf("%v,%v", loc.X, loc.Y)
	return fmt.Sprintf("%v", ans)
}

/***** P1 Functions *****/

func resolveTarget(targetId string) *geom.Coord2D[int] {
	inst := gInput[targetId]
	fmt.Println("resolving - ", inst.Str())
	switch inst.instType {
	case InstTypeExact:
		return inst.loc
	case InstTypeFrom:
		fromLoc := resolveTarget(inst.fromId)
		return fromLoc.MoveBy(inst.fromIdDist[0], inst.fromIdDist[1])
	case InstTypeBetween:
		loc1 := resolveTarget(inst.betweenIds[0])
		loc2 := resolveTarget(inst.betweenIds[1])
		return geom.Midpoint(loc1, loc2)
	}
	errz.HardAssert(false, "unrecognised instruction type | %v", inst.Str())
	return nil
}

/***** P2 Functions *****/

/***** Common Functions *****/

const (
	InstTypeExact = iota
	InstTypeFrom
	InstTypeBetween
)

type locInst struct {
	id         string
	loc        *geom.Coord2D[int]
	fromId     string
	fromIdDist []int
	betweenIds []string
	instType   int
}

func (o *locInst) Str() string {
	switch o.instType {
	case InstTypeExact:
		return fmt.Sprintf("%v at %v", o.id, o.loc.Str())
	case InstTypeFrom:
		return fmt.Sprintf("%v from %v %v", o.id, o.fromId, o.fromIdDist)
	case InstTypeBetween:
		return fmt.Sprintf("%v between %v and %v", o.id, o.betweenIds[0], o.betweenIds[1])
	}
	return ""
}

func newLocInst(line string) *locInst {
	tokens := strings.Split(line, " ")
	id := tokens[0]
	if strings.Contains(line, "at") {
		return &locInst{
			id:       id,
			loc:      parseCoord(tokens[3]),
			instType: InstTypeExact,
		}
	} else if strings.Contains(line, "from") {
		return &locInst{
			id:         id,
			fromId:     tokens[4],
			fromIdDist: parseFromDist(tokens[2]),
			instType:   InstTypeFrom,
		}
	} else if strings.Contains(line, "between") {
		return &locInst{
			id:         id,
			betweenIds: []string{tokens[3], tokens[5]},
			instType:   InstTypeBetween,
		}
	}
	errz.HardAssert(false, "unparseable instruction | %v", line)
	return nil
}

func getReverseFromInstruction(inst *locInst) *locInst {
	return &locInst{
		id:         inst.fromId,
		fromId:     inst.id,
		fromIdDist: []int{-1 * inst.fromIdDist[0], -1 * inst.fromIdDist[1]},
		instType:   InstTypeFrom,
	}
}

func parseFromDist(chunk string) []int {
	tokens := strings.Split(chunk, ",")
	c1, _ := strconv.Atoi(tokens[0])
	c2, _ := strconv.Atoi(tokens[1])
	return []int{c1, c2}
}

func parseCoord(chunk string) *geom.Coord2D[int] {
	tokens := strings.Split(chunk, ",")
	return geom.NewCoord2D(stringz.AtoI(tokens[0], -1), stringz.AtoI(tokens[1], -1))
}

/***** Input *****/

func ParseInput(inputFilePath string) {
	lines, err := iutils.FromFile(inputFilePath, false)
	errz.HardAssert(err == nil, "iutils error | %v", err)
	gInput = map[string]*locInst{}
	for _, line := range lines {
		inst := newLocInst(line)
		gInput[inst.id] = inst
	}
	for _, inst := range gInput {
		if inst.instType == InstTypeFrom {
			if _, ok := gInput[inst.fromId]; !ok {
				reverseInst := getReverseFromInstruction(inst)
				gInput[reverseInst.id] = reverseInst
			}
		}
	}
}
