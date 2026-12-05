package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const flagOrder = " +-#0"

type state struct {
	flags, width, precision        int
	widthPresent, precisionPresent int
	trace                          []rune
}

func (s *state) Write(p []byte) (int, error) {
	log.Fatal("FormatString wrote through the State")
	return 0, nil
}

func (s *state) Flag(c int) bool {
	s.trace = append(s.trace, rune(c))
	i := bytes.IndexByte([]byte(flagOrder), byte(c))
	return i >= 0 && s.flags&(1<<i) != 0
}

func (s *state) Width() (int, bool) {
	s.trace = append(s.trace, 'w')
	return s.width, s.widthPresent == 1
}

func (s *state) Precision() (int, bool) {
	s.trace = append(s.trace, 'p')
	return s.precision, s.precisionPresent == 1
}

type testCase struct {
	state
	verb rune
}

func main() {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", tc.flags, tc.width, tc.widthPresent,
			tc.precision, tc.precisionPresent, tc.verb)
		cases = append(cases, tc)
	}
	for flags := range 32 {
		for width := range 2 {
			for precision := range 2 {
				for _, verb := range []rune{'d', 0, '界', 0x1f642, -1, 0xd800, 0x10ffff, 0x110000} {
					add(testCase{state: state{flags: flags, width: -42, widthPresent: width,
						precision: 23, precisionPresent: precision}, verb: verb})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			verb := rune(random.Uint32())
			if random.IntN(2) == 0 {
				verb = rune(random.IntN(0x110001))
			}
			add(testCase{state: state{flags: random.IntN(32), width: int(random.Uint64()),
				precision: int(random.Uint64()), widthPresent: random.IntN(2), precisionPresent: random.IntN(2)}, verb: verb})
		}
	}
	for i, model := range check.LeanRows("godiff-fmt-format-string", len(cases), &input) {
		tc := cases[i]
		var expected []byte
		expected = append(expected, '%')
		for j := range flagOrder {
			if tc.flags&(1<<j) != 0 {
				expected = append(expected, flagOrder[j])
			}
		}
		if tc.widthPresent == 1 {
			expected = strconv.AppendInt(expected, int64(tc.width), 10)
		}
		if tc.precisionPresent == 1 {
			expected = strconv.AppendInt(append(expected, '.'), int64(tc.precision), 10)
		}
		expected = append(expected, string(tc.verb)...)
		got := fmt.FormatString(&tc.state, tc.verb)
		if string(tc.trace) != flagOrder+"wp" || got != string(expected) || fmt.Sprintf("%x", expected) != model {
			log.Fatalf("case %d %+v: Go %x, Lean %s, expected %x, callback trace %q", i, tc, got, model, expected, tc.trace)
		}
	}
	fmt.Printf("Go and Lean matched fmt.FormatString on %d directives\n", len(cases))
}
