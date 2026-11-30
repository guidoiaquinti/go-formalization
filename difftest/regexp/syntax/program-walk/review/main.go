package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"regexp/syntax"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Tag, Start   int
	Query        rune
	Instructions []syntax.Inst
	Want         string
}
type literal struct {
	fixture
	altered string
}

func main() {
	runeCase := func(flags uint32, runes []rune, query rune, want, altered string) literal {
		return literal{fixture{Query: query, Instructions: []syntax.Inst{{Op: syntax.InstRune, Arg: flags, Rune: runes}}, Want: want}, altered}
	}
	walk := func(start int, instructions []syntax.Inst, want, altered string) literal {
		return literal{fixture{Tag: 1, Start: start, Instructions: instructions, Want: want}, altered}
	}
	edge := func(op syntax.InstOp, out, arg uint32, runes ...rune) syntax.Inst {
		return syntax.Inst{Op: op, Out: out, Arg: arg, Rune: runes}
	}
	match := edge(syntax.InstMatch, 0, 0)
	fold := uint32(syntax.FoldCase)
	cases := []literal{
		runeCase(fold, []rune{'K'}, 'k', "0|true", "-1|false"),
		runeCase(0, []rune{'K'}, 'k', "-1|false", "0|true"),
		runeCase(fold, []rune{'ς'}, 'Σ', "0|true", "-1|false"),
		runeCase(fold, []rune{-1}, -1, "0|true", "-1|false"),
		runeCase(fold, []rune{-1}, '�', "-1|false", "0|true"),
		runeCase(0, []rune{10, 15, 0, 9}, 4, "-1|false", "1|true"),
		runeCase(0, []rune{1, 8, 3, 7, 4, 5, 8, 10, 11, 12}, 4, "2|true", "0|true"),
		runeCase(0, []rune{1, 2, 4, 6, 8, 10, 12, 14, 163}, 163, "-1|false", "4|true"),
		runeCase(0, []rune{1, 2, 4, 6, 8, 10, 12, 14, 163}, 14, "3|true", "-1|false"),
		walk(0, []syntax.Inst{edge(syntax.InstNop, 1, 0), edge(syntax.InstCapture, 2, 31), edge(syntax.InstRuneAny, 3, 0, -1), edge(syntax.InstRune1, 4, 0, 0x10000), match},
			"2|239,191,189,240,144,128,128:true|0", "2|:false|0"),
		walk(0, []syntax.Inst{edge(syntax.InstRune, 0, fold, 'Α'), edge(syntax.InstNop, 1, 0)}, "0|:false|0", "bounds|bounds|0"),
		walk(0, []syntax.Inst{edge(syntax.InstRune, 1, 0, '�'), match}, "0|:false|0", "0|239,191,189:true|0"),
		walk(0, []syntax.Inst{edge(syntax.InstEmptyWidth, 1, 0x1000000f), edge(syntax.InstCapture, 2, 99), edge(syntax.InstEmptyWidth, 3, 0xffffff80), match},
			"0|:false|143", "0|:false|4294967183"),
		walk(0, []syntax.Inst{edge(syntax.InstEmptyWidth, 1, 1), edge(syntax.InstFail, 2, 0), edge(syntax.InstNop, 2, 0)}, "0|:false|255", "0|:false|1"),
		walk(0, []syntax.Inst{edge(syntax.InstRune, 9, 0, 'x')}, "0|bounds|0", "0|120:false|0"),
		walk(0, nil, "bounds|bounds|bounds", "0|:false|0"),
	}
	cases = append(cases, walk(-1, []syntax.Inst{match}, "bounds|bounds|bounds", "0|:true|0"))
	if strconv.IntSize == 64 {
		entries := uint64(1) << 32
		cases = append(cases, walk(int(entries), []syntax.Inst{match}, "0|:true|0", "bounds|bounds|bounds"))
	}

	f, err := os.CreateTemp("", "go-lean-regexp-walk-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprint(&input, c.Tag, " ", c.Start, " ", c.Query, " ", len(c.Instructions))
		for _, inst := range c.Instructions {
			fmt.Fprint(&input, " ", int(inst.Op), " ", inst.Out, " ", inst.Arg, " ", len(inst.Rune))
			for _, r := range inst.Rune {
				fmt.Fprint(&input, " ", r)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-regexp-syntax-program-walk", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_REGEXP_PROGRAM_WALK", f.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanProgramWalk", "difftest/regexp/syntax/program-walk/testdata/program_test.go"))
	fmt.Printf("passed %d literal program walks and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
