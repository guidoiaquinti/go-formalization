package reflect_test

import (
	"fmt"
	"go/token"
	"reflect"
	"strings"
	"testing"
	"unicode"
)

func fieldNameLetter(r rune) bool { return r == '_' || unicode.IsLetter(r) }

func fieldNameGrammar(name string, first, rest func(rune) bool) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		if (i == 0 && !first(r)) || (i != 0 && !rest(r)) {
			return false
		}
	}
	return true
}

func TestGoLeanValidFieldNameControl(t *testing.T) {
	fixtures := []struct {
		name string
		want bool
	}{
		{"", false}, {"_", true}, {"var", true}, {"for", true},
		{"0", false}, {"_9", true}, {"A1", true}, {"λ٣", true}, {"٣λ", false},
		{"क", true}, {"𐐨", true}, {"A\u0301", false}, {"A²", false}, {"AⅨ", false}, {"😀", false},
		{"_\xff", false}, {"\xc0\xaf", false}, {"_\xe2\x82", false},
		{"mix\x00", false}, {"x\uFFFD", false}, {"a-b", false}, {"a.b", false},
	}
	direct := reflect.GoLeanIsValidFieldName
	letterOrDigit := func(r rune) bool { return fieldNameLetter(r) || unicode.IsDigit(r) }
	for _, impl := range []struct {
		name      string
		predicate func(string) bool
		failures  int
	}{
		{"Go", direct, 0},
		{"reject keywords", token.IsIdentifier, 2},
		{"allow initial digit", func(s string) bool { return fieldNameGrammar(s, letterOrDigit, letterOrDigit) }, 2},
		{"reject trailing digits", func(s string) bool { return fieldNameGrammar(s, fieldNameLetter, fieldNameLetter) }, 3},
		{"ASCII-only letters", func(s string) bool {
			asciiLetter := func(r rune) bool { return r < unicode.MaxASCII+1 && fieldNameLetter(r) }
			return fieldNameGrammar(s, asciiLetter, func(r rune) bool { return asciiLetter(r) || unicode.IsDigit(r) })
		}, 3},
		{"allow all Unicode numbers after first rune", func(s string) bool {
			return fieldNameGrammar(s, fieldNameLetter, func(r rune) bool { return fieldNameLetter(r) || unicode.IsNumber(r) })
		}, 2},
		{"drop malformed bytes", func(s string) bool { return direct(strings.ToValidUTF8(s, "")) }, 2},
		{"accept empty", func(s string) bool { return s == "" || direct(s) }, 1},
	} {
		var bad []string
		for _, fixture := range fixtures {
			if got := impl.predicate(fixture.name); got != fixture.want {
				bad = append(bad, fmt.Sprintf("%q got %t", fixture.name, got))
			}
		}
		if len(bad) != impl.failures {
			t.Fatalf("%s: %d mismatches, want %d (%v)", impl.name, len(bad), impl.failures, bad)
		}
		t.Logf("%s: %d/%d mismatches %v", impl.name, len(bad), len(fixtures), bad)
	}
}
