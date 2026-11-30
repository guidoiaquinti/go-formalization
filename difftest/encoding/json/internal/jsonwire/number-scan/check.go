package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const (
	initial = iota
	beforeInteger
	inInteger
	beforeFraction
	inFraction
	beforeExponent
	inExponent
	doneExponent
)

type fixture struct {
	Input string
	Cut   int
	Want  string
}

type scanResult struct {
	n, state int
	status   string
}

func (o scanResult) String() string {
	return fmt.Sprintf("%d %d %s", o.n, o.state, o.status)
}

var positive = regexp.MustCompile(`^(?:0|[1-9][0-9]*)`)
var digits = regexp.MustCompile(`^[0-9]+`)

func simple(input string) int {
	prefix := positive.FindString(input)
	rest := input[len(prefix):]
	if rest != "" && strings.ContainsRune(".eE", rune(rest[0])) {
		return 0
	}
	return len(prefix)
}

func scan(input string, n, state int) scanResult {
	if state == inInteger || state == inFraction || state == inExponent {
		n += len(digits.FindString(input[n:]))
		if n == len(input) {
			return scanResult{n, state, "ok"}
		}
		state++
	}
	position, phase := n, state
	if state == initial || state == beforeInteger {
		if strings.HasPrefix(input, "-") {
			position++
		}
		if position == len(input) {
			return scanResult{n, beforeInteger, "eof"}
		}
		integer := positive.FindString(input[position:])
		if integer == "" {
			return scanResult{position, state, "invalid"}
		}
		position += len(integer)
		phase = inInteger
		if integer == "0" {
			phase = beforeFraction
		}
	}
	if state <= beforeFraction && strings.HasPrefix(input[position:], ".") {
		start := position + 1
		fraction := digits.FindString(input[start:])
		if start == len(input) {
			return scanResult{position, beforeFraction, "eof"}
		}
		if fraction == "" {
			return scanResult{start, phase, "invalid"}
		}
		position, phase = start+len(fraction), inFraction
	}
	if state <= beforeExponent && position < len(input) && strings.ContainsRune("Ee", rune(input[position])) {
		start := position + 1
		if start < len(input) && strings.ContainsRune("+-", rune(input[start])) {
			start++
		}
		rawExponent := digits.FindString(input[start:])
		if start == len(input) {
			return scanResult{position, beforeExponent, "eof"}
		}
		if rawExponent == "" {
			return scanResult{start, phase, "invalid"}
		}
		return scanResult{start + len(rawExponent), inExponent, "ok"}
	}
	return scanResult{position, phase, "ok"}
}

func expected(c fixture) string {
	full := scan(c.Input, 0, initial)
	partial := scan(c.Input[:c.Cut], 0, initial)
	resumed := "-"
	if partial.status == "eof" || partial.status == "ok" && partial.n == c.Cut {
		resumed = scan(c.Input, partial.n, partial.state).String()
	}
	return fmt.Sprintf("%d|%d %s|%v|%v|%s", simple(c.Input), full.n, full.status, full, partial, resumed)
}

func main() {
	var cases []fixture
	for a := range 256 {
		for b := range 256 {
			cases = append(cases, fixture{Input: string([]byte{byte(a), byte(b)}), Cut: (a + b) % 3})
		}
	}
	for _, input := range []string{"", "-", "0", "00", "-012", "1", "1234567", "12.", "12.e4", "12.34FF",
		"0.123e45", "-12.34E-90", "1e", "1E+", "12.3e-\xff", "12.e", "0E-1]", "0e+a", "01.456", "0.1.2", "9e0e1",
		"9999999999999999999999999999999e-10000", " 2", "１２", "-", "1e+", "-\x00"} {
		for cut := 0; cut <= len(input); cut++ {
			cases = append(cases, fixture{Input: input, Cut: cut})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			const alphabet = "0123456789eE-+.\x00\xff, ]"
			data := make([]byte, random.Intn(25))
			for j := range data {
				data[j] = alphabet[random.Intn(len(alphabet))]
			}
			input := string(data)
			if i%3 == 0 {
				input = fmt.Sprintf("-%d.%03de%+d%s", random.Uint64(), random.Intn(1000), random.Intn(800)-400, input)
			}
			cases = append(cases, fixture{Input: input, Cut: random.Intn(len(input) + 1)})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Cut)
		for i := range len(c.Input) {
			fmt.Fprint(&input, " ", c.Input[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsonwire-number-scan")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsonwire-number-scan", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("input %q, cut %d: Lean got %q, want %q", c.Input, c.Cut, lean, c.Want)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONWIRE_NUMBER_SCAN", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanNumberScan",
		"difftest/encoding/json/internal/jsonwire/number-scan/testdata/number_scan_test.go"))
	fmt.Printf("%d number scanner cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
