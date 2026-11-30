package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Tok, Op          int
	Mask             uint64
	Rune             int32
	Identifier, Want string
}

func main() {
	cases := []fixture{
		{0, 0, 1, -1, "const", "token(0)|Operator(0)|-|true|-1|false|false|false|36"},
		{1, 1, 2, 'A', "aa", "EOF|:|EOF|true|97|true|false|true|51"},
		{21, 23, 0, '9', "if", "...|>>|...|false|57|false|true|true|56"},
		{47, 24, 0, '_', "_x", "|Operator(24)||false|127|true|false|false|10"},
		{63, 24, 1 << 63, 'F', "go", "token(63)|Operator(24)|-|true|102|true|false|true|33"},
		{64, 0, 1, 'G', "type", "token(64)|Operator(0)|-|false|103|true|false|false|61"},
		{48, 2, 0, 0x0661, "const", "token(48)|!|-|false|1633|false|false|false|36"},
	}
	f, err := os.CreateTemp("", "golean-review-token-helpers-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, c.Tok, c.Op, c.Mask, uint32(c.Rune), c.Identifier[0], c.Identifier[1], len(c.Identifier))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_SYNTAX_TOKEN_HELPERS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxTokenHelpers",
		"difftest/cmd/compile/internal/syntax/token-helpers/testdata/helpers_test.go"))
	var mismatches [9]int
	for i, got := range check.LeanRows("godiff-compiler-syntax-token-helpers", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		if got != c.Want {
			log.Fatalf("fixture %+v: Lean %q", c, got)
		}
		fields := strings.Split(got, "|")
		badHash := ((int(c.Identifier[0]) << 4) ^ (int(c.Identifier[1]) + len(c.Identifier))) % 64
		mutants := [9]string{fmt.Sprintf("token(%d)", c.Tok), fmt.Sprintf("Operator(%d)", c.Op), "-",
			fmt.Sprint(c.Mask&(1<<uint(c.Tok%64)) != 0), fmt.Sprint(c.Rune), "false", "false", "false", fmt.Sprint(badHash)}
		for j, mutant := range mutants {
			if fields[j] != mutant {
				mismatches[j]++
			}
		}
	}
	if want := [9]int{3, 3, 3, 1, 4, 4, 1, 3, 3}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
