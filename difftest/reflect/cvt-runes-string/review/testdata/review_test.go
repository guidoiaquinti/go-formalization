package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type leanReviewRunes []rune
type leanReviewRuneText string

func TestGoLeanReviewCvtRunesString(t *testing.T) {
	target := reflect.TypeFor[leanReviewRuneText]()
	cases := []struct {
		runes leanReviewRunes
		mode  int
		text  string
	}{
		{nil, 0, ""},
		{leanReviewRunes{}, 2, ""},
		{leanReviewRunes{'Z', 0x80, 'A'}, 0, "Z\xc2\x80A"},
		{leanReviewRunes{0x10000, 0, 0x7f}, 1, "\xf0\x90\x80\x80\x00\x7f"},
		{leanReviewRunes{-1, 0xd800, 0x110000}, 2, "\xef\xbf\xbd\xef\xbf\xbd\xef\xbf\xbd"},
		{leanReviewRunes{0xd7ff, 0xdfff, 0xe000}, 1, "\xed\x9f\xbf\xef\xbf\xbd\xee\x80\x80"},
		{leanReviewRunes{'e', 0x301, 0xe9}, 2, "e\xcc\x81\xc3\xa9"},
		{leanReviewRunes{0x10ffff, 'X', 0x1f642}, 0, "\xf4\x8f\xbf\xbfX\xf0\x9f\x99\x82"},
	}
	var rows strings.Builder
	for _, c := range cases {
		payload := slices.Clone(c.runes)
		src := reflect.ValueOf(&payload).Elem()
		switch c.mode {
		case 1:
			src = reflect.ValueOf(&struct{ hidden leanReviewRunes }{payload}).Elem().Field(0)
		case 2:
			src = reflect.ValueOf(&struct{ leanReviewRunes }{payload}).Elem().Field(0)
		}
		result, normalized := reflect.GoLeanCvtRunesString(src, target)
		ro, nilSlice := 0, 0
		if c.mode != 0 {
			ro = 1
		}
		if c.runes == nil {
			nilSlice = 1
		}
		if result.Type() != target || result.String() != c.text || result.CanAddr() || result.CanSet() ||
			result.CanInterface() != (ro == 0) || !normalized {
			t.Fatalf("runes %U mode %d yielded %q of type %v, normalized flags %t",
				c.runes, c.mode, result.String(), result.Type(), normalized)
		}
		for i := range payload {
			payload[i] = 'q'
		}
		if result.String() != c.text {
			t.Fatal("later source mutation changed the converted string")
		}
		fmt.Fprintf(&rows, "7 %d %d", ro, nilSlice)
		for _, r := range c.runes {
			fmt.Fprintf(&rows, " %d", r)
		}
		fmt.Fprintf(&rows, "|7 %d 0", ro)
		for _, b := range []byte(c.text) {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintln(&rows)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_CVT_RUNES_STRING"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
