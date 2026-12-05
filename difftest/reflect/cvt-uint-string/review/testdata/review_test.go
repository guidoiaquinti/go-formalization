package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanReviewUint uint64
type leanReviewString string

func TestGoLeanReviewCvtUintString(t *testing.T) {
	target := reflect.TypeFor[leanReviewString]()
	cases := []struct {
		x    uint64
		mode int
		text string
	}{
		{0, 0, "\x00"},
		{0x80, 1, "\xc2\x80"},
		{0xd7ff, 2, "\xed\x9f\xbf"},
		{0xd800, 2, "\xef\xbf\xbd"},
		{0xe000, 1, "\xee\x80\x80"},
		{0x10000, 0, "\xf0\x90\x80\x80"},
		{0x10ffff, 2, "\xf4\x8f\xbf\xbf"},
		{0x110000, 0, "\xef\xbf\xbd"},
		{1<<32 | 0x41, 1, "\xef\xbf\xbd"},
		{0xffff_ffff_8000_0041, 2, "\xef\xbf\xbd"},
	}
	var rows strings.Builder
	for _, c := range cases {
		var src reflect.Value
		switch c.mode {
		case 0:
			v := leanReviewUint(c.x)
			src = reflect.ValueOf(&v).Elem()
		case 1:
			src = reflect.ValueOf(&struct{ hidden uint64 }{c.x}).Elem().Field(0)
		case 2:
			src = reflect.ValueOf(&struct{ leanReviewUint }{leanReviewUint(c.x)}).Elem().Field(0)
		}
		result, normalized := reflect.GoLeanCvtUintString(src, target)
		ro := 0
		if c.mode != 0 {
			ro = 1
		}
		if result.Type() != target || result.String() != c.text || result.CanAddr() ||
			result.CanInterface() != (ro == 0) || !normalized {
			t.Fatalf("conversion of %#x (mode %d) has text %q, type %v and normalized flags %t",
				c.x, c.mode, result.String(), result.Type(), normalized)
		}
		fmt.Fprintf(&rows, "%d 7 %d|7 %d 0", c.x, ro, ro)
		for _, b := range []byte(c.text) {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintln(&rows)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_CVT_UINT_STRING"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
