package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var conversions = [...]struct {
	name string
	call func(rune) rune
}{
	{"ToUpper", unicode.ToUpper},
	{"ToLower", unicode.ToLower},
	{"ToTitle", unicode.ToTitle},
}

func reference() (map[rune][3]rune, []rune) {
	mappings := make(map[rune][3]rune)
	boundaries := map[rune]bool{
		math.MinInt32: true, -257: true, -1: true, unicode.MaxASCII + 1: true,
		0xd7ff: true, 0xd800: true, 0xdfff: true, 0xe000: true, 0xfffd: true,
		0xffff: true, 0x10000: true, unicode.MaxRune: true,
		unicode.MaxRune + 1: true, math.MaxInt32: true,
	}
	for r := rune(0); r <= unicode.MaxASCII; r++ {
		boundaries[r] = true
	}
	for _, span := range unicode.CaseRanges {
		lo, hi := rune(span.Lo), rune(span.Hi)
		boundaries[lo-1], boundaries[hi+1] = true, true
		for r := lo; r <= hi; r++ {
			boundaries[r] = true
			var mapped [3]rune
			for i, delta := range span.Delta {
				if delta == unicode.UpperLower {
					delta = 0
					if (r-lo)%2 == 0 && i == unicode.LowerCase {
						delta = 1
					} else if (r-lo)%2 != 0 && i != unicode.LowerCase {
						delta = -1
					}
				}
				mapped[i] = r + delta
			}
			mappings[r] = mapped
		}
	}
	cases := make([]rune, 0, len(boundaries)+60_000)
	for r := range boundaries {
		cases = append(cases, r)
	}
	slices.Sort(cases)
	return mappings, cases
}

func run() error {
	mappings, cases := reference()
	fixed := len(cases)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 10_000 {
			cases = append(cases, rune(random.IntN(unicode.MaxRune+1)), rune(random.Uint32()))
		}
	}

	var input bytes.Buffer
	for _, r := range cases {
		fmt.Fprintln(&input, r)
	}
	rows := check.LeanRows("godiff-unicode-case-conversion", len(cases), &input)
	for i, r := range cases {
		want, found := mappings[r]
		if !found {
			want = [3]rune{r, r, r}
		}
		for j, conversion := range conversions {
			if got := conversion.call(r); got != want[j] {
				return fmt.Errorf("%s(%#x) = %#x, expanded case table wants %#x", conversion.name, r, got, want[j])
			}
		}
		for selector := -1; selector <= 3; selector++ {
			expect := unicode.ReplacementChar
			if 0 <= selector && selector < len(want) {
				expect = want[selector]
			}
			if got := unicode.To(selector, r); got != expect {
				return fmt.Errorf("To(%d, %#x) = %#x, want %#x", selector, r, got, expect)
			}
		}
		if expected := fmt.Sprintf("%d %d %d %d %d %d %d %d",
			want[0], want[1], want[2], want[0], want[1], want[2],
			unicode.ReplacementChar, unicode.ReplacementChar); rows[i] != expected {
			return fmt.Errorf("rune %#x: Lean %q, want %q (case wrappers, valid and invalid To selectors)", r, rows[i], expected)
		}
	}
	fmt.Printf("Unicode %s: %d runes agreed per conversion, including %d deterministic cases (%d mapped points) and PCG seeds (17,0), (103,0), (2027,0)\n",
		unicode.Version, len(cases), fixed, len(mappings))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
