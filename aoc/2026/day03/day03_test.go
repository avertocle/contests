package day03

import (
	"testing"

	"github.com/avertocle/contests/aoc/testz"
)

func TestAll(t *testing.T) {
	testCases := [][]string{
		{"input_small_01.txt", "30", "50"},
		{"input_small_02.txt", "91", "196"},
		{"input_final.txt", "318", "1284"},
	}
	testz.Execute(t, testCases, ParseInput, []func() string{SolveP1, SolveP2})
}
