package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"strings"
	"text/scanner"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	data []byte
	line int
	ops  []int
}

func observe(tc testCase) string {
	var s scanner.Scanner
	s.Init(bytes.NewReader(tc.data))
	s.Line = tc.line
	var errors strings.Builder
	s.Error = func(_ *scanner.Scanner, message string) {
		switch message {
		case "invalid character NUL":
			errors.WriteByte('1')
		case "invalid UTF-8 encoding":
			errors.WriteByte('2')
		default:
			log.Fatalf("unexpected scanner error: %s", message)
		}
	}
	rows := make([]string, len(tc.ops))
	for i, op := range tc.ops {
		var ch rune
		if op == 0 {
			ch = s.Peek()
		} else {
			ch = s.Next()
		}
		if s.ErrorCount != errors.Len() {
			log.Fatalf("error count %d disagrees with callbacks %s", s.ErrorCount, errors.String())
		}
		rows[i] = fmt.Sprintf("%d:%d:%s", ch, s.Line, errors.String())
	}
	return strings.Join(rows, "|")
}

func main() {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d", tc.line, len(tc.ops))
		for _, op := range tc.ops {
			fmt.Fprintf(&input, " %d", op)
		}
		for rest := tc.data; len(rest) > 0; {
			ch, width := utf8.DecodeRune(rest)
			if ch == utf8.RuneError && width == 1 {
				ch = -3
			}
			fmt.Fprintf(&input, " %d", ch)
			rest = rest[width:]
		}
		input.WriteByte('\n')
		cases = append(cases, tc)
	}
	for _, source := range []string{"", "\ufeff", "\ufeff\ufeffa", "a\ufeff", "\x00\xff", "\xf0\x9f", "α\n�", strings.Repeat("x", 1023) + "α"} {
		var advance []int
		for range len(source) + 2 {
			advance = append(advance, 0, 0, 1)
		}
		add(testCase{[]byte(source), 7, advance})
		add(testCase{[]byte(source), 7, []int{1, 0, 0}})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(21))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			if random.IntN(3) == 0 {
				data = append([]byte("\ufeff"), data...)
			}
			ops := []int{0, 0, 1}
			if random.IntN(2) == 0 {
				ops = []int{1, 0, 0}
			}
			for range random.IntN(17) {
				ops = append(ops, random.IntN(2))
			}
			add(testCase{data, random.IntN(4), ops})
		}
	}
	for i, lean := range check.LeanRows("godiff-scanner-rune-lookahead", len(cases), &input) {
		tc := cases[i]
		if got := observe(tc); got != lean {
			log.Fatalf("case %d: source %x, line %d, operations %v: Go %s, Lean %s", i, tc.data, tc.line, tc.ops, got, lean)
		}
	}
	fmt.Printf("Go and Lean matched Scanner.Peek and Scanner.Next on %d operation traces\n", len(cases))
}
