package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp/syntax"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fragment struct {
	Index    uint32
	Nullable bool
	Links    []uint32
}

type fixture struct {
	Start, NumCap int
	Left, Right   fragment
	Nongreedy     bool
	Op            uint8
	Code          []syntax.Inst
	Want          string
}

func ends(links []uint32) (uint32, uint32) {
	if len(links) == 0 {
		return 0, 0
	}
	return links[0], links[len(links)-1]
}

func writeLink(code []syntax.Inst, link, target uint32) {
	if link%2 == 0 {
		code[link/2].Out = target
	} else {
		code[link/2].Arg = target
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func expected(row fixture) string {
	var receipts []string
	emit := func(f fragment, code []syntax.Inst) {
		var wire strings.Builder
		head, tail := ends(f.Links)
		fmt.Fprintf(&wire, ":%d,%d,%d,%t:%d,%d:", f.Index, head, tail, f.Nullable, row.Start, row.NumCap)
		for j, i := range code {
			if j > 0 {
				wire.WriteByte(';')
			}
			fmt.Fprintf(&wire, "%d,%d,%d", i.Op, i.Out, i.Arg)
		}
		receipts = append(receipts, wire.String())
	}
	left, right := row.Left, row.Right
	base := row.Code
	code := slices.Clone(base)
	if left.Index == 0 || right.Index == 0 {
		emit(fragment{}, code)
	} else {
		for _, link := range left.Links {
			writeLink(code, link, right.Index)
		}
		emit(fragment{left.Index, left.Nullable && right.Nullable, right.Links}, code)
	}
	code = slices.Clone(base)
	switch {
	case left.Index == 0:
		emit(right, code)
	case right.Index == 0:
		emit(left, code)
	default:
		index := uint32(len(code))
		code = append(code, syntax.Inst{Op: syntax.InstAlt, Out: left.Index, Arg: right.Index})
		if len(left.Links) > 0 && len(right.Links) > 0 {
			writeLink(code, left.Links[len(left.Links)-1], right.Links[0])
		}
		emit(fragment{index, left.Nullable || right.Nullable, slices.Concat(left.Links, right.Links)}, code)
	}
	// The exit location is independent of the child entry location.
	exitField := func(index uint32) uint32 {
		return index*2 + uint32(boolInt(!row.Nongreedy))
	}
	branch := func(entry, exit uint32) syntax.Inst {
		if row.Nongreedy {
			return syntax.Inst{Op: syntax.InstAlt, Out: exit, Arg: entry}
		}
		return syntax.Inst{Op: syntax.InstAlt, Out: entry, Arg: exit}
	}
	index := uint32(len(base))
	head, _ := ends(left.Links)
	code = append(slices.Clone(base), branch(left.Index, head))
	emit(fragment{index, true, slices.Concat([]uint32{exitField(index)}, left.Links)}, code)
	cycle := append(slices.Clone(base), branch(left.Index, 0))
	for _, link := range left.Links {
		writeLink(cycle, link, index)
	}
	loop := fragment{index, true, []uint32{exitField(index)}}
	emit(loop, cycle)
	if left.Nullable {
		emit(fragment{index + 1, true, []uint32{exitField(index + 1), exitField(index)}},
			append(slices.Clone(cycle), branch(left.Index, exitField(index))))
	} else {
		emit(loop, cycle)
	}
	emit(fragment{left.Index, left.Nullable, loop.Links}, cycle)
	emit(fragment{index, true, []uint32{2 * index}},
		append(slices.Clone(base), syntax.Inst{Op: syntax.InstEmptyWidth, Arg: uint32(row.Op)}))
	return strings.Join(receipts, "|")
}

func makeFixture(bodyLength, leftShape, rightShape, mask int, op uint8, random *rand.Rand) fixture {
	row := fixture{Start: 2, NumCap: 4, Nongreedy: mask&4 != 0, Op: op, Code: make([]syntax.Inst, bodyLength)}
	row.Code[0].Op = syntax.InstFail
	for i := 1; i < bodyLength; i++ {
		row.Code[i] = syntax.Inst{Op: syntax.InstAltMatch, Out: uint32((i + 1) % bodyLength), Arg: uint32(i - 1)}
		if random != nil {
			row.Code[i].Op = syntax.InstOp(random.Intn(256))
			row.Code[i].Out = random.Uint32()
			row.Code[i].Arg = random.Uint32()
		}
	}
	build := func(index uint32, shape int, nullable bool) fragment {
		if shape == 0 {
			return fragment{}
		}
		fields := []uint32{index * 2, index*2 + 1, index*2 + 2, index*2 + 3}
		links := slices.Clone(fields[:shape-1])
		if random != nil {
			random.Shuffle(len(fields), func(i, j int) { fields[i], fields[j] = fields[j], fields[i] })
			links = slices.Clone(fields[:shape-1])
		}
		for i, link := range links {
			var next uint32
			if i+1 < len(links) {
				next = links[i+1]
			}
			writeLink(row.Code, link, next)
		}
		return fragment{index, nullable, links}
	}
	row.Left = build(1, leftShape, mask&1 != 0)
	row.Right = build(3, rightShape, mask&2 != 0)
	if random != nil {
		row.Start = random.Intn(bodyLength)
		row.NumCap = random.Intn(128)
	}
	return row
}

func main() {
	var cases []fixture
	for op := range 256 {
		for left := range 6 {
			for right := range 6 {
				for mask := range 8 {
					cases = append(cases, makeFixture(5, left, right, mask, uint8(op), nil))
				}
			}
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			cases = append(cases, makeFixture(5+random.Intn(8), random.Intn(6), random.Intn(6), random.Intn(8), uint8(random.Intn(256)), random))
		}
	}
	var input bytes.Buffer
	for _, row := range cases {
		lh, lt := ends(row.Left.Links)
		rh, rt := ends(row.Right.Links)
		fmt.Fprint(&input, row.Start, " ", row.NumCap, " ", row.Left.Index, " ", lh, " ", lt, " ", boolInt(row.Left.Nullable),
			" ", row.Right.Index, " ", rh, " ", rt, " ", boolInt(row.Right.Nullable), " ", boolInt(row.Nongreedy), " ", row.Op)
		for _, i := range row.Code {
			fmt.Fprint(&input, " ", int(i.Op), " ", i.Out, " ", i.Arg)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-regexp-compiler-fragments")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-regexp-syntax-compiler-fragments", len(cases), &input) {
		row := cases[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q, want %q", i, row, lean, row.Want)
		}
		must(encoder.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_COMPILER_FRAGMENTS", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanCompilerFragments",
		"difftest/regexp/syntax/compiler-fragments/testdata/fragments_test.go"))
	fmt.Printf("%d compiler fragment cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
