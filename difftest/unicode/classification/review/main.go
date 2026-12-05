package main

import (
	"fmt"
	"log"
	"unicode"
)

func main() {
	fixtures := []struct {
		name              string
		r                 rune
		got, want, mutant bool
	}{
		{"IsDigit excludes superscript two", '²', unicode.IsDigit('²'), false, unicode.IsNumber('²')},
		{"IsDigit accepts Arabic-Indic zero", '٠', unicode.IsDigit('٠'), true, false},
		{"IsLetter includes titlecase", 'ǅ', unicode.IsLetter('ǅ'), true, unicode.IsUpper('ǅ') || unicode.IsLower('ǅ')},
		{"IsLetter includes an uncased letter", '中', unicode.IsLetter('中'), true, unicode.IsUpper('中') || unicode.IsLower('中')},
		{"IsUpper excludes titlecase", 'ǅ', unicode.IsUpper('ǅ'), false, unicode.IsTitle('ǅ')},
		{"IsUpper accepts supplementary letters", '𐐀', unicode.IsUpper('𐐀'), true, false},
		{"IsLower includes the micro sign", 'µ', unicode.IsLower('µ'), true, false},
		{"IsLower excludes the feminine ordinal", 'ª', unicode.IsLower('ª'), false, unicode.IsLetter('ª')},
		{"IsLower accepts supplementary letters", '𐐨', unicode.IsLower('𐐨'), true, false},
	}
	for _, f := range fixtures {
		if f.got != f.want || f.mutant == f.want {
			log.Fatalf("%s (%U): Go=%t mutant=%t expected=%t", f.name, f.r, f.got, f.mutant, f.want)
		}
	}
	for _, r := range []rune{-1, 0xd800, unicode.MaxRune + 1, 1<<31 - 1} {
		if unicode.IsDigit(r) || unicode.IsLetter(r) || unicode.IsUpper(r) || unicode.IsLower(r) {
			log.Fatalf("unexpected classification for %U", r)
		}
	}
	fmt.Printf("%d classification controls rejected their mutations; four nonmembers checked\n", len(fixtures))
}
