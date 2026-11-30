package main

import (
	"errors"
	"fmt"
	"log"
	"math/big"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var tokenFault = errors.New("scripted Rat token failure")

type tokenState struct {
	fmt.ScanState
	text  string
	fail  bool
	calls int
}

func (s *tokenState) Token(skip bool, pred func(rune) bool) ([]byte, error) {
	s.calls++
	if !skip || pred == nil || !pred('/') || pred(',') || pred('p') {
		log.Fatal("unexpected Rat token request")
	}
	if s.fail {
		return nil, tokenFault
	}
	return []byte(s.text), nil
}

type fixture struct {
	verb              rune
	text              string
	nilReceiver, fail bool
	scan, unmarshal   string
}

func failure(text string) string {
	fields := make([]string, len(text))
	for i, b := range []byte(text) {
		fields[i] = strconv.Itoa(int(b))
	}
	return "err:" + strings.Join(fields, ",")
}

func observe(z *big.Rat, f func() error, token bool) (out string) {
	defer func() {
		if v := recover(); v != nil {
			if _, ok := v.(runtime.Error); !ok || z != nil {
				panic(v)
			}
			out = "panic"
		}
	}()
	err := f()
	if token && err != tokenFault {
		log.Fatalf("token fault replaced by %v", err)
	}
	if err != nil {
		return failure(err.Error())
	}
	return z.String()
}

func main() {
	invalidVerb := failure("Rat.Scan: invalid verb")
	invalidSyntax := failure("Rat.Scan: invalid syntax")
	badUTF8 := failure("math/big: cannot unmarshal \"\\xff\\x00\" into a *big.Rat")
	badRatio := failure("math/big: cannot unmarshal \"1/0\" into a *big.Rat")
	cases := []fixture{
		{'q', "1/2", false, true, failure(tokenFault.Error()), "1/2"},
		{'v', "1/2", true, true, failure(tokenFault.Error()), "panic"},
		{'q', "1/2", true, false, invalidVerb, "panic"},
		{'x', "1/0", false, false, invalidVerb, badRatio},
		{'g', "1/0", false, false, invalidSyntax, badRatio},
		{'G', string([]byte{0xff, 0}), false, false, invalidSyntax, badUTF8},
		{'Ｅ', "1/2", false, false, invalidVerb, "1/2"},
	}
	for _, verb := range "efgEFGv" {
		cases = append(cases, fixture{verb, "-3/6", false, false, "-1/2", "-1/2"})
	}
	var input strings.Builder
	for _, c := range cases {
		receiver, fail := 1, 0
		if c.nilReceiver {
			receiver = 0
		}
		if c.fail {
			fail = 1
		}
		fmt.Fprint(&input, receiver, " ", c.verb, " ", fail)
		for _, b := range []byte(c.text) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	rows := check.LeanRows("godiff-math-big-rat-text-input", len(cases), strings.NewReader(input.String()))
	for i, result := range rows {
		c := cases[i]
		var scanTarget, decodeTarget *big.Rat
		if !c.nilReceiver {
			scanTarget, decodeTarget = big.NewRat(-7, 13), big.NewRat(-7, 13)
		}
		state := &tokenState{text: c.text, fail: c.fail}
		scan := observe(scanTarget, func() error { return scanTarget.Scan(state, c.verb) }, c.fail)
		unmarshal := observe(decodeTarget, func() error { return decodeTarget.UnmarshalText([]byte(c.text)) }, false)
		want := c.scan + "|" + c.unmarshal
		if state.calls != 1 || scan+"|"+unmarshal != want || result != want {
			log.Fatalf("row %d: token calls %d, native %q, Lean %q, want %q", i, state.calls, scan+"|"+unmarshal, result, want)
		}
	}
	mutants := []struct {
		row    int
		result string
	}{
		{0, invalidVerb + "|1/2"},
		{1, "panic|panic"},
		{4, invalidVerb + "|" + badRatio},
		{5, invalidSyntax + "|" + failure("math/big: cannot unmarshal \"�\\x00\" into a *big.Rat")},
		{6, "1/2|1/2"},
		{10, invalidVerb + "|-1/2"},
	}
	for _, m := range mutants {
		if rows[m.row] == m.result {
			log.Fatalf("fixture %d: altered observation survived", m.row)
		}
	}
	fmt.Printf("passed %d literal Rat.Scan and Rat.UnmarshalText controls and rejected %d altered observations\n", len(cases), len(mutants))
}
