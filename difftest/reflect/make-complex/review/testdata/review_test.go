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

type leanReviewC64 complex64
type leanReviewC128 complex128

func TestGoLeanReviewMakeComplex(t *testing.T) {
	narrow := reflect.TypeFor[leanReviewC64]()
	wide := reflect.TypeFor[leanReviewC128]()
	type pair = [2]uint64
	cases := []struct {
		input, stored pair
		target        reflect.Type
		mode          int
		flags         uint
		nan           uint
	}{
		{pair{0x3ff0000010000000, 0x3ff0000030000000}, pair{0x3f800000, 0x3f800002}, narrow, 0, 143, 0},
		{pair{0xb690000000000000, 0x3690000000000001}, pair{0x80000000, 1}, narrow, 1, 175, 0},
		{pair{0x47efffffefffffff, 0x47effffff0000000}, pair{0x7f7fffff, 0x7f800000}, narrow, 2, 175, 0},
		{pair{0xfff000000000002a, 0x3ff0000010000001}, pair{0, 0x3f800001}, narrow, 1, 175, 1},
		{pair{0xbff0000000000000, 0x7ff80000000abcd0}, pair{0xbf800000, 0}, narrow, 2, 175, 2},
		{pair{0, 0x8000000000000000}, pair{0, 0x80000000}, narrow, 0, 143, 0},
		{pair{0xfff000000000002a, 0x7ff0000000000042}, pair{0xfff000000000002a, 0x7ff0000000000042}, wide, 2, 176, 0},
		{pair{0x3ff0000010000001, 1}, pair{0x3ff0000010000001, 1}, wide, 1, 176, 0},
		{pair{0x8000000000000000, 0}, pair{0x8000000000000000, 0}, wide, 0, 144, 0},
		{pair{0x7ff0000000000000, 0xfff0000000000000}, pair{0x7ff0000000000000, 0xfff0000000000000}, wide, 0, 144, 0},
		{pair{0x7ff80000000000ab, 0xbff0000000000001}, pair{0x7ff80000000000ab, 0xbff0000000000001}, wide, 1, 176, 0},
		{pair{0x7ff0000000000001, 0xfff8000000000002}, pair{}, narrow, 2, 175, 3},
	}
	var rows strings.Builder
	for i, c := range cases {
		var initial leanReviewC128
		source := reflect.ValueOf(&initial).Elem()
		switch c.mode {
		case 1:
			source = reflect.ValueOf(&struct{ hidden leanReviewC128 }{}).Elem().Field(0)
		case 2:
			source = reflect.ValueOf(&struct{ leanReviewC128 }{}).Elem().Field(0)
		}
		result, flags, stored := reflect.GoLeanMakeComplex(source, c.input[0], c.input[1], c.target)
		ro := 0
		if c.mode != 0 {
			ro = 1
		}
		if result.Type() != c.target || flags != c.flags ||
			result.CanInterface() != (ro == 0) || result.CanAddr() || result.CanSet() {
			t.Fatalf("case %d: unexpected type or flags: %v flags=%d", i, result.Type(), flags)
		}
		var want [2]string
		for j := range stored {
			if c.nan&(1<<j) != 0 {
				if !math.IsNaN(float64(math.Float32frombits(uint32(stored[j])))) {
					t.Fatalf("case %d component %d: got %#x, want NaN", i, j, stored[j])
				}
				want[j] = "NaN"
			} else {
				if stored[j] != c.stored[j] {
					t.Fatalf("case %d component %d: got %#x, want %#x", i, j, stored[j], c.stored[j])
				}
				want[j] = strconv.FormatUint(c.stored[j], 10)
			}
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d|%d %d %s %s\n", i+20, ro, c.target.Size(), c.input[0], c.input[1],
			i+20, c.flags, want[0], want[1])
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_MAKE_COMPLEX"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
