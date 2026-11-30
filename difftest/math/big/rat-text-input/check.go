package main

import (
	"errors"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var tokenError = errors.New("scripted Rat token failure")

type scanState struct {
	input string
	fail  bool
	calls int
}

func unexpected()                               { panic("unexpected Rat.Scan callback") }
func (*scanState) Read([]byte) (int, error)     { unexpected(); return 0, nil }
func (*scanState) ReadRune() (rune, int, error) { unexpected(); return 0, 0, nil }
func (*scanState) UnreadRune() error            { unexpected(); return nil }
func (*scanState) SkipSpace()                   { unexpected() }
func (*scanState) Width() (int, bool)           { unexpected(); return 0, false }

func (s *scanState) Token(skip bool, pred func(rune) bool) ([]byte, error) {
	s.calls++
	if !skip || pred == nil {
		log.Fatal("Rat.Scan did not request its whitespace-skipping token predicate")
	}
	for _, r := range []rune{'+', '-', '/', '.', '0', '9', 'e', 'E', ' ', 'x', 'p', '_', ',', '\ufffd', '\u03b1'} {
		if got, want := pred(r), strings.ContainsRune("+-/0123456789.eE", r); got != want {
			log.Fatalf("Rat.Scan predicate for %q = %v, want %v", r, got, want)
		}
	}
	if s.fail {
		return nil, tokenError
	}
	return []byte(s.input), nil
}

type fixture struct {
	input        string
	receiver     int
	verb         rune
	tokenFailure bool
}

func observe(z *big.Rat, call func() error, sentinel bool) (receipt string) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(runtime.Error); !ok || z != nil {
				panic(r)
			}
			receipt = "panic"
		}
	}()
	err := call()
	if sentinel && err != tokenError {
		log.Fatalf("token error replaced with %v", err)
	}
	if err != nil {
		fields := make([]string, len(err.Error()))
		for i, b := range []byte(err.Error()) {
			fields[i] = strconv.Itoa(int(b))
		}
		return "err:" + strings.Join(fields, ",")
	}
	return z.String()
}

func native(c fixture) string {
	makeTarget := func() *big.Rat {
		if c.receiver == 0 {
			return nil
		}
		if c.receiver == 1 {
			return new(big.Rat)
		}
		return big.NewRat(-7, 13)
	}
	s := scanState{input: c.input, fail: c.tokenFailure}
	z := makeTarget()
	scan := observe(z, func() error { return z.Scan(&s, c.verb) }, c.tokenFailure)
	if s.calls != 1 {
		log.Fatalf("Rat.Scan called token %d times", s.calls)
	}
	z = makeTarget()
	decode := observe(z, func() error { return z.UnmarshalText([]byte(c.input)) }, false)
	return scan + "|" + decode
}

func main() {
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, c := range rows {
			fault := 0
			if c.tokenFailure {
				fault = 1
			}
			fmt.Fprint(&input, c.receiver, " ", c.verb, " ", fault)
			for _, b := range []byte(c.input) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-math-big-rat-text-input", len(rows), strings.NewReader(input.String())) {
			c := rows[i]
			if want := native(c); got != want {
				log.Fatalf("%s fixture %+v: Lean %q, native %q", label, c, got, want)
			}
		}
		fmt.Printf("%s: %d Rat text adapter rows\n", label, len(rows))
	}
	verbs := []rune{'e', 'f', 'g', 'E', 'F', 'G', 'v', 'x', '%', 'α', 0}
	var fixed []fixture
	for _, text := range []string{
		"", "-", "0", "1/2", "-0xA/0b10", "1/0", "1e1000001", "0e9223372036854775807",
		"1.25e-2", "0x1.8p-1", " \t3", "1/2\n", "\x00\xff", "α😀", "\u200b", "\ufffd", "\"\\",
	} {
		for _, verb := range verbs {
			for receiver := range 3 {
				fixed = append(fixed, fixture{text, receiver, verb, false}, fixture{text, receiver, verb, true})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				var s string
				if i%3 == 0 {
					s = fmt.Sprintf("%d/%d", rng.Intn(20000)-10000, rng.Intn(1000))
				} else if i%3 == 1 {
					s = fmt.Sprintf("%d.%05de%d", rng.Intn(1000)-500, rng.Intn(100000), rng.Intn(43)-21)
				} else {
					blob := make([]byte, rng.Intn(29))
					_, _ = rng.Read(blob)
					s = string(blob)
				}
				rows[i] = fixture{s, rng.Intn(3), verbs[rng.Intn(len(verbs))], rng.Intn(4) == 0}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
