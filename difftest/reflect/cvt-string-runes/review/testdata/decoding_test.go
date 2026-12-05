package reflect_test

import (
	"reflect"
	"slices"
	"testing"
)

type leanReviewRune int32
type leanReviewRunes []leanReviewRune
type leanReviewString string

func TestGoLeanReviewCvtStringRunes(t *testing.T) {
	private := reflect.ValueOf(&struct{ hidden leanReviewString }{"\xed\xa0\x80x"}).Elem().Field(0)
	for _, c := range []struct {
		source   reflect.Value
		target   reflect.Type
		want     []rune
		readOnly bool
	}{
		{reflect.ValueOf(""), reflect.TypeFor[[]rune](), nil, false},
		{reflect.ValueOf("🪿A"), reflect.TypeFor[leanReviewRunes](), []rune{0x1fabf, 'A'}, false},
		{private, reflect.TypeFor[leanReviewRunes](), []rune{0xfffd, 0xfffd, 0xfffd, 'x'}, true},
		{reflect.ValueOf("\xf0\x9fA"), reflect.TypeFor[[]rune](), []rune{0xfffd, 0xfffd, 'A'}, false},
		{reflect.ValueOf("\x00\xf4\x8f\xbf\xbf"), reflect.TypeFor[[]rune](), []rune{0, 0x10ffff}, false},
	} {
		result, normalized := reflect.GoLeanCvtStringRunes(c.source, c.target)
		if !normalized || result.Type() != c.target || result.CanAddr() || result.CanSet() ||
			result.CanInterface() == c.readOnly || result.IsNil() {
			t.Fatalf("conversion metadata for %q: type=%v, addressable=%t, CanInterface=%t, nil=%t",
				c.source.String(), result.Type(), result.CanAddr(), result.CanInterface(), result.IsNil())
		}
		var got []rune
		for i := range result.Len() {
			got = append(got, rune(result.Index(i).Int()))
		}
		if !slices.Equal(got, c.want) {
			t.Fatalf("conversion of %q = %U, want %U", c.source.String(), got, c.want)
		}
		if !c.readOnly && len(c.want) != 0 {
			other, _ := reflect.GoLeanCvtStringRunes(c.source, c.target)
			result.Index(0).SetInt(0x20)
			if other.Index(0).Int() != int64(c.want[0]) {
				t.Fatal("two results unexpectedly share writable elements")
			}
		}
	}
}
