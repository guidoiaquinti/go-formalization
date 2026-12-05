package main

import (
	"fmt"
	"log"
	"unicode"
)

func main() {
	for _, f := range []struct {
		input rune
		want  [3]rune
	}{
		{-1, [3]rune{-1, -1, -1}},
		{'z', [3]rune{'Z', 'z', 'Z'}},
		{'İ', [3]rune{'İ', 'i', 'İ'}},
		{'ı', [3]rune{'I', 'ı', 'I'}},
		{'Ǆ', [3]rune{'Ǆ', 'ǆ', 'ǅ'}},
		{'ǅ', [3]rune{'Ǆ', 'ǆ', 'ǅ'}},
		{'ā', [3]rune{'Ā', 'ā', 'Ā'}},
		{'𐐨', [3]rune{'𐐀', '𐐨', '𐐀'}},
		{unicode.MaxRune + 1, [3]rune{unicode.MaxRune + 1, unicode.MaxRune + 1, unicode.MaxRune + 1}},
	} {
		got := [3]rune{unicode.ToUpper(f.input), unicode.ToLower(f.input), unicode.ToTitle(f.input)}
		if got != f.want {
			log.Fatalf("case mapping of %U = %U, want %U", f.input, got, f.want)
		}
	}
	// The titlecase digraph has distinct upper, lower, and title results.
	if unicode.ToUpper('ǅ') == 'ǅ' || unicode.ToLower('ǅ') == 'ǅ' || unicode.ToUpper('Ǆ') == 'ǅ' {
		log.Fatal("identity and uppercase substitutes must differ on digraph fixtures")
	}
	fmt.Println("nine independent Unicode case fixtures passed")
}
