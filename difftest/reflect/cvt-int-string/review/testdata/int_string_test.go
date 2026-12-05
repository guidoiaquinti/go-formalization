package reflect_test

import (
	"reflect"
	"testing"
)

type leanReviewInt int64
type leanReviewString string
type leanReviewOtherString string

func TestGoLeanCvtIntStringReview(t *testing.T) {
	ordinary := func(x int64) reflect.Value {
		return reflect.ValueOf(leanReviewInt(x))
	}
	addressable := func(x int64) reflect.Value {
		y := leanReviewInt(x)
		return reflect.ValueOf(&y).Elem()
	}
	private := func(x int64) reflect.Value {
		return reflect.ValueOf(&struct{ hidden leanReviewInt }{leanReviewInt(x)}).Elem().Field(0)
	}
	embedded := func(x int64) reflect.Value {
		return reflect.ValueOf(&struct{ leanReviewInt }{leanReviewInt(x)}).Elem().Field(0)
	}
	cases := []struct {
		x    int64
		want string
	}{
		{0, "\x00"},
		{0x800, "\xe0\xa0\x80"},
		{0xd7ff, "\xed\x9f\xbf"},
		{0xd800, "\xef\xbf\xbd"},
		{0x10ffff, "\xf4\x8f\xbf\xbf"},
		{0x110000, "\xef\xbf\xbd"},
		{1<<32 + 65, "\xef\xbf\xbd"},
		{-1<<32 + 65, "\xef\xbf\xbd"},
	}
	sources := []struct {
		prepare func(int64) reflect.Value
		ro      bool
	}{
		{ordinary, false}, {addressable, false}, {private, true}, {embedded, true},
	}
	targets := []reflect.Type{reflect.TypeFor[leanReviewString](), reflect.TypeFor[leanReviewOtherString]()}
	for _, c := range cases {
		for _, s := range sources {
			src := s.prepare(c.x)
			for _, target := range targets {
				got, normalized := reflect.GoLeanCvtIntString(src, target)
				if got.String() != c.want || got.Type() != target || got.CanAddr() ||
					got.CanSet() || got.CanInterface() == s.ro || !normalized {
					t.Fatalf("x=%d target=%v ro=%t: got bytes %x type=%v addr=%t interface=%t normalized=%t, want bytes %x",
						c.x, target, s.ro, got.String(), got.Type(), got.CanAddr(), got.CanInterface(), normalized, c.want)
				}
			}
		}
	}
	t.Logf("%d independent signed conversion and metadata cases passed", len(cases)*len(sources)*len(targets))
}
