package reflect_test

import (
	"reflect"
	"testing"
	"unicode"
)

func TestGoLeanIsLetterReview(t *testing.T) {
	cases := []struct {
		r    rune
		want bool
	}{
		{'A', true}, {'z', true}, {'_', true},
		{'é', true}, {'日', true}, {'𐐀', true},
		{'0', false}, {'Ⅰ', false}, {'²', false},
		{'\u0301', false}, {0xd800, false}, {-1, false}, {0x110000, false},
	}
	var asciiFailures, numericFailures int
	for _, c := range cases {
		got := reflect.GoLeanIsLetter(c.r)
		if got != c.want {
			t.Fatalf("isLetter(%U) = %t, want %t", c.r, got, c.want)
		}
		ascii := 'A' <= c.r && c.r <= 'Z' || 'a' <= c.r && c.r <= 'z' || c.r == '_'
		if ascii != c.want {
			asciiFailures++
		}
		if (got || unicode.IsNumber(c.r)) != c.want {
			numericFailures++
		}
	}
	if asciiFailures != 3 || numericFailures != 3 {
		t.Fatalf("unexpected failure counts: ASCII=%d number=%d", asciiFailures, numericFailures)
	}
	t.Log("Thirteen rune controls passed. ASCII-only and accepting numbers each failed three.")
}
