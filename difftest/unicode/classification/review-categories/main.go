package main

import (
	"fmt"
	"log"
	"math"
	"unicode"
)

func main() {
	categories := []struct {
		name       string
		classifier func(rune) bool
		subtypes   []*unicode.RangeTable
	}{
		{"IsMark", unicode.IsMark, []*unicode.RangeTable{unicode.Mc, unicode.Me, unicode.Mn}},
		{"IsNumber", unicode.IsNumber, []*unicode.RangeTable{unicode.Nd, unicode.Nl, unicode.No}},
		{"IsPunct", unicode.IsPunct, []*unicode.RangeTable{unicode.Pc, unicode.Pd, unicode.Pe, unicode.Pf, unicode.Pi, unicode.Po, unicode.Ps}},
		{"IsSymbol", unicode.IsSymbol, []*unicode.RangeTable{unicode.Sc, unicode.Sk, unicode.Sm, unicode.So}},
	}
	var expected [unicode.MaxRune + 1]uint8
	for i, category := range categories {
		mask := uint8(1 << i)
		for _, subtype := range category.subtypes {
			for _, span := range subtype.R16 {
				for r := rune(span.Lo); r <= rune(span.Hi); r += rune(span.Stride) {
					expected[r] |= mask
				}
			}
			for _, span := range subtype.R32 {
				for r := rune(span.Lo); r <= rune(span.Hi); r += rune(span.Stride) {
					expected[r] |= mask
				}
			}
		}
	}

	for r, membership := range expected {
		for i, category := range categories {
			want := membership&(1<<i) != 0
			if got := category.classifier(rune(r)); got != want {
				log.Fatalf("%s(%#x) = %t, subcategory union gives %t", category.name, r, got, want)
			}
		}
	}
	outside := []rune{math.MinInt32, -256, -1, unicode.MaxRune + 1, math.MaxInt32}
	for _, r := range outside {
		for _, category := range categories {
			if category.classifier(r) {
				log.Fatalf("%s(%d) accepted an out-of-range rune", category.name, r)
			}
		}
	}
	fmt.Printf("IsMark, IsNumber, IsPunct and IsSymbol matched their subcategory unions on %d signed runes each\n",
		len(expected)+len(outside))
}
