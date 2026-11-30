package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"regexp/syntax"
	"slices"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Opcode int
	Query  rune
	Runes  []rune
	Want   string
}

func oracle(c fixture) string {
	class, match := false, false
	switch syntax.Op(c.Opcode) {
	case syntax.OpLiteral:
		class = len(c.Runes) == 1
		match = class && c.Runes[0] == c.Query
	case syntax.OpCharClass:
		class = true
		type bounds struct{ low, high rune }
		var pairs []bounds
		for i := range len(c.Runes) / 2 {
			pairs = append(pairs, bounds{c.Runes[2*i], c.Runes[2*i+1]})
		}
		match = slices.ContainsFunc(pairs, func(interval bounds) bool {
			return c.Query >= interval.low && c.Query <= interval.high
		})
		if !match && len(c.Runes)%2 == 1 && c.Query >= c.Runes[len(c.Runes)-1] {
			return "true panic"
		}
	case syntax.OpAnyChar:
		class, match = true, true
	case syntax.OpAnyCharNotNL:
		class, match = true, c.Query != '\n'
	}
	if c.Opcode < 0 {
		return "panic panic"
	}
	return strconv.FormatBool(class) + " " + strconv.FormatBool(match)
}

func main() {
	var cases []fixture
	for op := -1; op < 256; op++ {
		for _, query := range []rune{math.MinInt32, -1, 0, '\n', 'a', 'z', 0x10ffff, math.MaxInt32} {
			for _, runes := range [][]rune{
				nil, {-1}, {'a'}, {0, 10}, {'a', 'z', -1}, {5, -1, 'a', 'z'}, {0, 10, 11, 20},
			} {
				cases = append(cases, fixture{Opcode: op, Query: query, Runes: runes})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		opcodes := []syntax.Op{syntax.OpLiteral, syntax.OpCharClass, syntax.OpAnyChar, syntax.OpAnyCharNotNL}
		for i := range 20_000 {
			op := opcodes[i%len(opcodes)]
			query := rune(random.Uint32())
			runes := make([]rune, random.Intn(9))
			for j := range runes {
				runes[j] = rune(random.Uint32())
			}
			if len(runes) > 0 && i%3 == 0 {
				query = runes[random.Intn(len(runes))]
			}
			cases = append(cases, fixture{Opcode: int(op), Query: query, Runes: runes})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Opcode, " ", c.Query)
		for _, endpoint := range c.Runes {
			fmt.Fprint(&input, " ", endpoint)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-syntax-class-match")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-regexp-syntax-class-match", len(cases), &input) {
		c := cases[i]
		c.Want = oracle(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_SYNTAX_CLASS_MATCH", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanClassMatch",
		"difftest/regexp/syntax/class-match/testdata/class_match_test.go"))
	fmt.Printf("%d cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
