package json

import (
	"testing"
	"unicode"
)

func TestGoLeanIsLetterOrDigit(t *testing.T) {
	check := func(r rune) {
		want := r == '_' || unicode.Is(unicode.Letter, r) || unicode.Is(unicode.Number, r)
		if got := isLetterOrDigit(r); got != want {
			t.Fatalf("rune %#x: got %t, want %t", r, got, want)
		}
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		check(r)
	}
	for _, r := range []rune{-1 << 31, -1, unicode.MaxRune + 1, 1<<31 - 1} {
		check(r)
	}
}
