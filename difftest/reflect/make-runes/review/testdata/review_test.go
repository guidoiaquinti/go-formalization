package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanReviewRunes []rune

func TestGoLeanReviewMakeRunes(t *testing.T) {
	target := reflect.TypeFor[leanReviewRunes]()
	cases := []struct {
		backing          []rune
		low, high, limit int
		ro               bool
		want             string
	}{
		{nil, 0, 0, 0, false, "7 151 1 0 0;"},
		{[]rune{9, -2147483648, 55296, 1114112, 40}, 1, 3, 4, false, "7 151 0 2 3 -2147483648 55296; 0 55296"},
		{[]rune{9, -2147483648, 55296, 1114112, 40}, 2, 4, 5, true, "7 183 0 2 3 55296 1114112; 0 1114112"},
		{[]rune{9, -2147483648, 55296, 1114112, 40}, 4, 4, 5, false, "7 151 0 0 1;"},
	}
	var rows strings.Builder
	for i, c := range cases {
		view := c.backing[c.low:c.high:c.limit]
		source := reflect.ValueOf(view)
		ro, nilCode := 0, 0
		if c.ro {
			source = reflect.ValueOf(&struct{ hidden []rune }{view}).Elem().Field(0)
			ro = 1
		}
		if view == nil {
			nilCode = 1
		}
		out, flags := reflect.GoLeanMakeRunes(source, view, target)
		if out.Type() != target || out.CanAddr() || out.CanSet() || out.CanInterface() == c.ro {
			t.Fatalf("unexpected type or permissions: %v flags=%d", out.Type(), flags)
		}
		fmt.Fprintf(&rows, "7 %d %d %d %d %d %d", ro, nilCode, i+7, c.low, len(view), cap(view))
		for _, b := range c.backing {
			fmt.Fprintf(&rows, " %d", b)
		}
		var observed strings.Builder
		fmt.Fprintf(&observed, "7 %d %d %d %d", flags, nilCode, out.Len(), out.Cap())
		if out.IsNil() != (view == nil) {
			t.Fatal("nilness changed")
		}
		for j := range out.Len() {
			fmt.Fprintf(&observed, " %d", out.Index(j).Int())
		}
		observed.WriteByte(';')
		if len(view) != 0 {
			view[0] = 0
		}
		for j := range out.Len() {
			fmt.Fprintf(&observed, " %d", out.Index(j).Int())
		}
		if observed.String() != c.want {
			t.Fatalf("got %q, want %q", observed.String(), c.want)
		}
		if !c.ro && cap(view) > len(view) {
			out.Slice(0, cap(view)).Index(cap(view) - 1).SetInt(-99)
			if c.backing[c.limit-1] != -99 {
				t.Fatal("write through resliced result did not reach original storage")
			}
			if c.limit < len(c.backing) && c.backing[c.limit] != 40 {
				t.Fatal("write escaped the clipped capacity")
			}
		}
		fmt.Fprintf(&rows, "|%s\n", c.want)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_MAKE_RUNES"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
