package reflect_test

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanReviewF32 float32

func TestGoLeanReviewMakeFloat32(t *testing.T) {
	named := reflect.TypeFor[leanReviewF32]()
	builtin := reflect.TypeFor[float32]()
	cases := []struct {
		word   uint32
		target reflect.Type
		mode   int
		wide   uint64
		nan    bool
		flags  uint
	}{
		{0, builtin, 0, 0, false, 141},
		{0x80000000, named, 1, 0x8000000000000000, false, 173},
		{1, named, 0, 0x36a0000000000000, false, 141},
		{0x3f800001, builtin, 0, 0x3ff0000020000000, false, 141},
		{0xff800000, named, 2, 0xfff0000000000000, false, 173},
		{0x7f800001, named, 1, 0, true, 173},
		{0xff812345, builtin, 2, 0, true, 173},
		{0x7fc05432, named, 0, 0, true, 141},
		{0xffc00001, named, 2, 0, true, 173},
	}
	var rows strings.Builder
	for i, c := range cases {
		var initial leanReviewF32
		source := reflect.ValueOf(&initial).Elem()
		switch c.mode {
		case 1:
			source = reflect.ValueOf(&struct{ hidden leanReviewF32 }{}).Elem().Field(0)
		case 2:
			source = reflect.ValueOf(&struct{ leanReviewF32 }{}).Elem().Field(0)
		}
		result, flags, stored := reflect.GoLeanMakeFloat32(source, c.word, c.target)
		ro := 0
		if c.mode != 0 {
			ro = 1
		}
		if result.Type() != c.target || stored != c.word || flags != c.flags ||
			result.CanInterface() != (ro == 0) || result.CanAddr() || result.CanSet() {
			t.Fatalf("word %#08x yielded %#08x as %v flags=%d, want %v flags=%d",
				c.word, stored, result.Type(), flags, c.target, c.flags)
		}
		wide := result.Float()
		if c.nan && !math.IsNaN(wide) || !c.nan && math.Float64bits(wide) != c.wide {
			t.Fatalf("word %#08x oddly widened to %#016x", c.word, math.Float64bits(wide))
		}
		fmt.Fprintf(&rows, "%d %d %d|%d %d %d\n", i+20, ro, c.word, i+20, c.flags, c.word)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_MAKE_FLOAT32"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
