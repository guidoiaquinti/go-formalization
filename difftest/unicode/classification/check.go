package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var categories = [...]struct {
	name   string
	tables []*unicode.RangeTable
	goFn   func(rune) bool
}{
	{"IsDigit", []*unicode.RangeTable{unicode.Nd}, unicode.IsDigit},
	{"IsLetter", []*unicode.RangeTable{unicode.L}, unicode.IsLetter},
	{"IsUpper", []*unicode.RangeTable{unicode.Lu}, unicode.IsUpper},
	{"IsLower", []*unicode.RangeTable{unicode.Ll}, unicode.IsLower},
	{"IsTitle", []*unicode.RangeTable{unicode.Lt}, unicode.IsTitle},
	{"IsControl", []*unicode.RangeTable{unicode.Cc}, unicode.IsControl},
	{"IsSpace", []*unicode.RangeTable{unicode.White_Space}, unicode.IsSpace},
	{"IsMark", []*unicode.RangeTable{unicode.M}, unicode.IsMark},
	{"IsNumber", []*unicode.RangeTable{unicode.N}, unicode.IsNumber},
	{"IsPunct", []*unicode.RangeTable{unicode.P}, unicode.IsPunct},
	{"IsSymbol", []*unicode.RangeTable{unicode.S}, unicode.IsSymbol},
	{"IsGraphic", unicode.GraphicRanges, unicode.IsGraphic},
	{"IsPrint", []*unicode.RangeTable{unicode.L, unicode.M, unicode.N, unicode.P, unicode.S,
		{R16: []unicode.Range16{{Lo: 0x20, Hi: 0x20, Stride: 1}}}}, unicode.IsPrint},
}

// Expand the published category ranges to point membership independently of
// the classifiers and their Latin-1 dispatch.
func reference() ([]uint16, []rune) {
	membership := make([]uint16, unicode.MaxRune+1)
	boundaries := map[rune]bool{}
	for r := rune(0); r <= unicode.MaxLatin1; r++ {
		boundaries[r] = true
	}
	for _, r := range []rune{math.MinInt32, -257, -256, -2, -1, 0x100, 0xd7ff, 0xd800,
		0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, unicode.MaxRune, unicode.MaxRune + 1, math.MaxInt32} {
		boundaries[r] = true
	}
	for category, spec := range categories {
		expand := func(lo, hi, stride rune) {
			for r := lo; r <= hi; r += stride {
				membership[r] |= 1 << category
			}
			for _, edge := range []rune{lo, lo + stride, hi - stride, hi} {
				boundaries[edge-1] = true
				boundaries[edge] = true
				boundaries[edge+1] = true
			}
		}
		for _, table := range spec.tables {
			for _, span := range table.R16 {
				expand(rune(span.Lo), rune(span.Hi), rune(span.Stride))
			}
			for _, span := range table.R32 {
				expand(rune(span.Lo), rune(span.Hi), rune(span.Stride))
			}
		}
	}
	cases := make([]rune, 0, len(boundaries)+60_000)
	for r := range boundaries {
		cases = append(cases, r)
	}
	slices.Sort(cases)
	return membership, cases
}

func run() error {
	membership, cases := reference()
	boundaries := len(cases)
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
	model := check.LeanRows("godiff-unicode-classification", len(cases), &input)
	for i, r := range cases {
		var mask uint16
		if 0 <= r && r <= unicode.MaxRune {
			mask = membership[r]
		}
		var expected [len(categories)]string
		for index, spec := range categories {
			want := mask&(1<<index) != 0
			if got := spec.goFn(r); got != want {
				return fmt.Errorf("%s(%#x) = %t, category membership %t", spec.name, r, got, want)
			}
			expected[index] = strconv.FormatBool(want)
		}
		want := strings.Join(expected[:], " ")
		if model[i] != want {
			return fmt.Errorf("rune %#x: Lean %q, want %q (Digit Letter Upper Lower Title Control Space Mark Number Punct Symbol Graphic Print)", r, model[i], want)
		}
	}
	fmt.Printf("Unicode %s: %d runes agreed for each classification, including %d boundaries and PCG seeds (17,0), (103,0), (2027,0)\n",
		unicode.Version, len(cases), boundaries)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
