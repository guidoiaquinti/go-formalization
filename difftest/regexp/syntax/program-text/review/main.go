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
	Prefix, Code, Expression, Want string
	Args                           []string
	Start                          int
	Value                          uint32
	Instructions                   []syntax.Inst
	NilRunes                       []bool
}
type literal struct {
	fixture
	builder, u32, instruction, program string
	column                             int
	wrong                              string
}

func main() {
	cases := []literal{
		{fixture{Prefix: "P\xff\x00", Code: "\xff", Expression: "x`\xff\x00", Args: []string{"", "ab", "", "\xff"}, Start: 0, Value: math.MaxUint32,
			Instructions: []syntax.Inst{{Op: syntax.InstRune, Out: math.MaxUint32, Arg: 1}}, NilRunes: []bool{true}},
			"P\xff\x00ab\xff", "4294967295", "rune <nil>rune \"\"/i -> 4294967295", "  0*\trune <nil>rune \"\"/i -> 4294967295\n", 4, "rune \"\"/i -> 4294967295"},
		{fixture{Code: "x", Expression: "\n", Start: 1, Value: 0,
			Instructions: []syntax.Inst{{Op: syntax.InstRune, Out: 3, Rune: []rune{}}, {Op: syntax.InstMatch}}, NilRunes: []bool{false, true}},
			"", "0", "rune \"\" -> 3", "  0\trune \"\" -> 3\n  1*\tmatch\n", 4, "rune <nil>rune \"\" -> 3"},
		{fixture{Prefix: "start:", Code: "not a class", Expression: "Ω", Start: -1, Value: 2147483648,
			Instructions: []syntax.Inst{{Op: syntax.InstRune1, Out: 5, Arg: 1, Rune: []rune{'\n', '"', '\\', 0x7f, 0xa0, 0x10000, -1, 0xd800}}}, NilRunes: []bool{false}},
			"start:", "2147483648", `rune1 "\n\"\\\x7f\u00a0\U00010000\ufffd\ufffd" -> 5`,
			"  0\t" + `rune1 "\n\"\\\x7f\u00a0\U00010000\ufffd\ufffd" -> 5` + "\n", 3, "-2147483648"},
		{fixture{Prefix: "\xff", Start: 7, Value: 1000000000, Instructions: []syntax.Inst{{Op: syntax.InstOp(255)}}, NilRunes: []bool{true}},
			"\xff", "1000000000", "", "  0\t\n", 7, "  0\t\n"},
		{fixture{Prefix: "X", Code: "", Expression: "", Start: 0, Value: 42},
			"X", "42", "alt -> 0, 0", "", 6, "  0*\talt -> 0, 0\n"},
	}
	cases = append(cases,
		literal{fixture{Prefix: "pre", Code: "\x00\xff", Expression: "\xff", Args: []string{"L", "R"}, Start: 0, Value: 9,
			Instructions: []syntax.Inst{{Op: syntax.InstAltMatch, Out: 2, Arg: 7}}, NilRunes: []bool{true}},
			"preLR", "9", "altmatch -> 2, 7", "  0*\taltmatch -> 2, 7\n", 0, "\x00"},
		literal{fixture{Prefix: "raw\x00", Code: "a", Expression: "`", Args: []string{"b", "c"}, Start: 33, Value: 10,
			Instructions: []syntax.Inst{{Op: syntax.InstEmptyWidth, Out: 1, Arg: 125}}, NilRunes: []bool{false}},
			"raw\x00bc", "10", "empty 125 -> 1", "  0\tempty 125 -> 1\n", 2, "raw\x00cb"},
	)

	many := make([]syntax.Inst, 1001)
	var program strings.Builder
	for i := range many {
		many[i].Op = syntax.InstMatch
		star := ""
		if i == 1000 {
			star = "*"
		}
		fmt.Fprintf(&program, "%3d%s\tmatch\n", i, star)
	}
	cases = append(cases, literal{
		fixture{Prefix: "B", Start: 1000, Value: 1001, Instructions: many, NilRunes: make([]bool, len(many))},
		"B", "1001", "match", program.String(), 6, strings.Replace(program.String(), "1000*", "1000", 1),
	})
	f, err := os.CreateTemp("", "go-lean-regexp-program-text-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	wire := func(text string) string {
		octets := make([]string, len(text))
		for i, b := range []byte(text) {
			octets[i] = strconv.Itoa(int(b))
		}
		return strings.Join(octets, ",")
	}
	for i := range cases {
		c := &cases[i]
		fields := []string{c.Code, "error parsing regexp: " + c.Code + ": `" + c.Expression + "`", c.builder, c.u32, c.instruction, c.Prefix + c.instruction, c.program, c.Prefix + c.program}
		for j := range fields {
			fields[j] = wire(fields[j])
		}
		c.Want = strings.Join(fields, "|")
		fmt.Fprint(&input, c.Start, " ", c.Value, " ", len(c.Args), " ", len(c.Instructions))
		for _, s := range append([]string{c.Prefix, c.Code, c.Expression}, c.Args...) {
			fmt.Fprint(&input, " ", len(s))
			for _, b := range []byte(s) {
				fmt.Fprint(&input, " ", b)
			}
		}
		for j, inst := range c.Instructions {
			nilRunes := 0
			if c.NilRunes[j] {
				nilRunes = 1
			}
			fmt.Fprint(&input, " ", int(inst.Op), " ", inst.Out, " ", inst.Arg, " ", nilRunes, " ", len(inst.Rune))
			for _, r := range inst.Rune {
				fmt.Fprint(&input, " ", r)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-regexp-syntax-program-text", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if got != c.Want || strings.Split(got, "|")[c.column] == wire(c.wrong) {
			log.Fatalf("row %d failed literal program text check", i)
		}
	}
	must(os.Setenv("GOLEAN_REGEXP_PROGRAM_TEXT", f.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanProgramText", "difftest/regexp/syntax/program-text/testdata/program_text_test.go"))
	fmt.Printf("passed %d literal text receipts and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
