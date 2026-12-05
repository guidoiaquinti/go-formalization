package reflect_test

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type leanReviewF32 float32
type leanReviewF64 float64

func TestGoLeanReviewMakeFloat(t *testing.T) {
	narrow := reflect.TypeFor[leanReviewF32]()
	wide := reflect.TypeFor[leanReviewF64]()
	cases := []struct {
		input, stored uint64
		target        reflect.Type
		mode          int
		flags         uint
		nan           bool
	}{
		{0x3ff0000010000000, 0x3f800000, narrow, 0, 141, false},
		{0x3ff0000030000000, 0x3f800002, narrow, 1, 173, false},
		{0x3ff0000010000001, 0x3f800001, narrow, 2, 173, false},
		{0xb690000000000000, 0x80000000, narrow, 0, 141, false},
		{0x3690000000000001, 1, narrow, 1, 173, false},
		{0x47efffffefffffff, 0x7f7fffff, narrow, 0, 141, false},
		{0x47effffff0000000, 0x7f800000, narrow, 2, 173, false},
		{0xfff000000000002a, 0, narrow, 1, 173, true},
		{0xfff000000000002a, 0xfff000000000002a, wide, 2, 174, false},
		{0x8000000000000000, 0x8000000000000000, wide, 0, 142, false},
		{0x3ff0000010000001, 0x3ff0000010000001, wide, 1, 174, false},
		{0x0000000000000001, 0x0000000000000001, wide, 0, 142, false},
	}
	var rows strings.Builder
	for i, c := range cases {
		var initial leanReviewF64
		source := reflect.ValueOf(&initial).Elem()
		switch c.mode {
		case 1:
			source = reflect.ValueOf(&struct{ hidden leanReviewF64 }{}).Elem().Field(0)
		case 2:
			source = reflect.ValueOf(&struct{ leanReviewF64 }{}).Elem().Field(0)
		}
		result, flags, stored := reflect.GoLeanMakeFloat(source, c.input, c.target)
		ro := 0
		if c.mode != 0 {
			ro = 1
		}
		want := strconv.FormatUint(c.stored, 10)
		matches := stored == c.stored
		if c.nan {
			want = "NaN"
			matches = math.IsNaN(float64(math.Float32frombits(uint32(stored))))
		}
		if result.Type() != c.target || !matches || flags != c.flags ||
			result.CanInterface() != (ro == 0) || result.CanAddr() || result.CanSet() {
			t.Fatalf("word %#016x yielded %#x as %v flags=%d, want %s as %v flags=%d",
				c.input, stored, result.Type(), flags, want, c.target, c.flags)
		}
		fmt.Fprintf(&rows, "%d %d %d %d|%d %d %s\n", i+20, ro, c.target.Size(), c.input, i+20, c.flags, want)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_MAKE_FLOAT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
