package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"regexp/syntax"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Start, NumCap                                         int
	Opcode                                                uint8
	Arg, LeftHead, LeftTail, RightHead, RightTail, Target uint32
	Body                                                  []syntax.Inst
	Want                                                  string
}
type literal struct {
	fixture
	old, patched, joined        string
	patchFailure, appendFailure string
	links                       string
	bound64, bound32            int64
}

func main() {
	const old = "5,0,0;0,3,4;6,0,9"
	original := []syntax.Inst{{Op: syntax.InstFail}, {Op: syntax.InstAlt, Out: 3, Arg: 4}, {Op: syntax.InstNop, Arg: 9}}
	partial := []syntax.Inst{{Op: syntax.InstFail}, {Op: syntax.InstAlt, Out: 3, Arg: 99}, {Op: syntax.InstNop, Arg: 9}}
	cases := []literal{
		{fixture{Start: -3, NumCap: 7, Opcode: 255, Arg: math.MaxUint32, LeftHead: 2, LeftTail: 3, RightHead: 5, RightTail: 6, Target: 9, Body: original},
			old, "5,0,0;0,9,9;6,9,9", "5,0,0;0,3,5;6,0,9", "", "", "2,6", 4294967296, 7},
		{fixture{Start: 2, NumCap: 7, Opcode: 4, Arg: 2147483647, LeftHead: 2, LeftTail: 2, RightHead: 5, RightTail: 5, Target: 42, Body: partial},
			"5,0,0;0,3,99;6,0,9", "5,0,0;0,42,42;6,0,9", "5,0,0;0,5,99;6,0,9", "bounds", "", "2,5", 2147483648, 7},
		{fixture{Start: 3, NumCap: 7, Opcode: 5, Arg: 2, LeftHead: 4, LeftTail: 99, RightHead: 7, RightTail: 9, Target: 11, Body: original},
			old, "5,0,0;0,3,4;6,11,9", old, "", "bounds", "0,0", 7, 7},
		{fixture{Start: 0, NumCap: 7, Opcode: 1, Arg: 0, LeftHead: 0, LeftTail: 99, RightHead: 5, RightTail: 7, Target: math.MaxUint32, Body: original},
			old, old, old, "", "", "5,7", 7, 7},
		{fixture{Start: 0, NumCap: 0, Opcode: 2, Arg: 1, LeftHead: 9, LeftTail: 99, Target: 0},
			"", "", "", "bounds", "", "9,99", 2, 2},
		{fixture{Start: 0, NumCap: -5, Opcode: 3, Arg: math.MaxUint32, Target: 1},
			"", "", "", "", "", "0,0", 4294967296, 0},
	}
	f, err := os.CreateTemp("", "go-lean-regexp-compile-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	var want, altered []string
	for _, width := range []int{32, 64} {
		for _, c := range cases {
			oldState := fmt.Sprintf("%d,%d:", c.Start, c.NumCap)
			n := len(c.Body)
			code := func(op int, arg uint32) string {
				prefix := c.old
				if n > 0 {
					prefix += ";"
				}
				return prefix + fmt.Sprintf("%d,0,%d", op, arg)
			}
			capBound := c.bound64
			if width == 32 {
				capBound = c.bound32
			}
			fields := []string{
				fmt.Sprintf("%d,%d", c.Target, c.Target), "0,2:5,0,0", "0,0,0,false",
				fmt.Sprintf(":%d,0,0,true:%s%s", n, oldState, code(int(c.Opcode), 0)),
				fmt.Sprintf(":%d,%d,%d,true:%s%s", n, 2*n, 2*n, oldState, code(6, 0)),
				fmt.Sprintf(":%d,%d,%d,true:%d,%d:%s", n, 2*n, 2*n, c.Start, capBound, code(2, c.Arg)),
				c.patchFailure + "::" + oldState + c.patched,
				c.appendFailure + ":" + c.links + ":" + oldState + c.joined,
			}
			receipt := strings.Join(fields, "|")
			want = append(want, receipt)
			if c.patched != c.old {
				fields[6] = c.patchFailure + "::" + oldState + c.old
			} else {
				fields[1] = "0,0:"
			}
			altered = append(altered, strings.Join(fields, "|"))
			fmt.Fprint(&input, width, " ", c.Opcode, " ", c.Arg, " ", c.Start, " ", c.NumCap, " ", c.LeftHead, " ", c.LeftTail, " ", c.RightHead, " ", c.RightTail, " ", c.Target)
			for _, inst := range c.Body {
				fmt.Fprint(&input, " ", int(inst.Op), " ", inst.Out, " ", inst.Arg)
			}
			fmt.Fprintln(&input)
			if width == strconv.IntSize {
				payload := c.fixture
				payload.Want = receipt
				must(enc.Encode(payload))
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-regexp-syntax-compiler-primitives", len(want), strings.NewReader(input.String())) {
		if got != want[i] || got == altered[i] {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, want[i], altered[i])
		}
	}
	must(os.Setenv("GOLEAN_REGEXP_COMPILER_PRIMITIVES", f.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanCompilerPrimitives", "difftest/regexp/syntax/compiler-primitives/testdata/compiler_test.go"))
	fmt.Printf("passed %d native and %d exact Lean compiler primitive receipts\n", len(cases), len(want))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
