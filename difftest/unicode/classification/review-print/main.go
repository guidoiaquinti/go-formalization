package main

import (
	"fmt"
	"log"
	"math"
	"strings"
	"unicode"
)

func main() {
	// These are the non-ASCII Zs members in Unicode 17.0.0.
	const extraGraphicSpaces = "\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u202f\u205f\u3000"
	check := func(r rune) {
		wantPrint := r == ' ' || unicode.IsLetter(r) || unicode.IsMark(r) ||
			unicode.IsNumber(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
		wantGraphic := wantPrint || strings.ContainsRune(extraGraphicSpaces, r)
		if got := unicode.IsPrint(r); got != wantPrint {
			log.Fatalf("IsPrint(%#x) = %t, component categories give %t", r, got, wantPrint)
		}
		if got := unicode.IsGraphic(r); got != wantGraphic {
			log.Fatalf("IsGraphic(%#x) = %t, component categories give %t", r, got, wantGraphic)
		}
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		check(r)
	}
	outside := []rune{math.MinInt32, -256, -1, unicode.MaxRune + 1, math.MaxInt32}
	for _, r := range outside {
		check(r)
	}
	fmt.Printf("IsGraphic and IsPrint matched category composition for %d signed runes each\n",
		int(unicode.MaxRune)+1+len(outside))
}
