package main

import (
	"bytes"
	"fmt"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"log"
	"math/rand/v2"
	"strings"
	"text/scanner"
	"unicode"
)

var diagnosticCodes = map[string]int{
	"invalid char escape":                          3,
	"literal not terminated":                       4,
	"invalid char literal":                         5,
	"comment not terminated":                       6,
	"invalid character NUL":                        1,
	"invalid UTF-8 encoding":                       2,
	"invalid radix point in octal literal":         12,
	"invalid radix point in binary literal":        13,
	"decimal literal has no digits":                20,
	"hexadecimal literal has no digits":            21,
	"octal literal has no digits":                  22,
	"binary literal has no digits":                 23,
	"'E' exponent requires decimal mantissa":       30,
	"'e' exponent requires decimal mantissa":       31,
	"'P' exponent requires hexadecimal mantissa":   32,
	"'p' exponent requires hexadecimal mantissa":   33,
	"exponent has no digits":                       34,
	"hexadecimal mantissa requires a 'p' exponent": 35,
	"'_' must separate successive digits":          36,
}

func numericDiagnostic(message string) int {
	if code := diagnosticCodes[message]; code != 0 {
		return code
	}
	for prefix, name := range []string{"decimal literal", "hexadecimal literal", "octal literal", "binary literal"} {
		for digit := '0'; digit <= '9'; digit++ {
			if message == fmt.Sprintf("invalid digit %q in %s", digit, name) {
				return 100 + 10*prefix + int(digit-'0')
			}
		}
	}
	log.Fatalf("unexpected scanner diagnostic %q", message)
	return 0
}

type testCase struct {
	mode       uint
	whitespace uint64
	custom     bool
	data       []byte
}

func observe(tc testCase) string {
	var s scanner.Scanner
	s.Init(bytes.NewReader(tc.data))
	s.Mode, s.Whitespace = tc.mode, tc.whitespace
	if tc.custom {
		s.IsIdentRune = func(r rune, i int) bool {
			return r == '-' || i > 0 && r == '_' || unicode.IsLetter(r)
		}
	}
	var events []string
	s.Error = func(_ *scanner.Scanner, message string) {
		events = append(events, fmt.Sprint(numericDiagnostic(message)))
	}
	var rows []string
	for range len(tc.data) + 1 {
		token := s.Scan()
		if s.ErrorCount != len(events) {
			log.Fatalf("unexpected error count %d", s.ErrorCount)
		}
		rows = append(rows, fmt.Sprintf("%d:%d:%d:%d:%x:%s", token, s.Offset, s.Line, s.Column,
			s.TokenText(), strings.Join(events, ",")))
		if token == scanner.EOF {
			return strings.Join(rows, "|")
		}
	}
	log.Fatalf("scanner failed to reach EOF on %x", tc.data)
	return ""
}

func main() {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		custom := 0
		if tc.custom {
			custom = 1
		}
		fmt.Fprintf(&input, "%d %d %d", tc.mode, tc.whitespace, custom)
		for _, b := range tc.data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		cases = append(cases, tc)
	}
	for _, mode := range []uint{0, scanner.GoTokens, scanner.GoTokens &^ scanner.SkipComments, scanner.ScanInts, scanner.ScanFloats} {
		for _, text := range []string{"", "\ufeff", "\ufeffa\n", "a_9 九９", "0x1.p-2 .3 088", "0B02.0", "'x' ''", "\"x\\z\"", "a// tail\nb", "/*x*/a", "/*x", "\x00\xff", " \x60raw\x60 "} {
			add(testCase{mode: mode, whitespace: scanner.GoWhitespace, data: []byte(text)})
			add(testCase{mode: mode, custom: true, data: []byte(text)})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		chunks := []string{"a", "九", "９", "_", "1", "0", "0x", "0o", "b", "E", ".", "_", "'", "\"", "\\", "x",
			"\x60", "\n", " ", "\t", "-", "+", "/", "/*", "*/", "//", "\x00", "\xff", "\ufeff"}
		for range 20000 {
			var data []byte
			for range random.IntN(21) {
				data = append(data, chunks[random.IntN(len(chunks))]...)
			}
			mode := uint(random.IntN(1024))
			if random.IntN(2) == 0 {
				mode = scanner.GoTokens
			}
			space := uint64(scanner.GoWhitespace)
			if random.IntN(4) == 0 {
				space = uint64(1)<<' ' | uint64(1)<<uint(random.IntN(64))
			}
			add(testCase{mode: mode, whitespace: space, custom: random.IntN(4) == 0, data: data})
		}
	}
	for i, lean := range check.LeanRows("godiff-scanner-scan", len(cases), &input) {
		if got := observe(cases[i]); got != lean {
			log.Fatalf("case %d (mode %d, whitespace %x, custom %t, input %x):\nGo   %s\nLean %s",
				i, cases[i].mode, cases[i].whitespace, cases[i].custom, cases[i].data, got, lean)
		}
	}
	fmt.Printf("Go and Lean matched Scanner.Scan on %d streams\n", len(cases))
}
