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

func TestGoLeanReviewCvtComplex(t *testing.T) {
	narrow := reflect.TypeFor[leanReviewC64]()
	wide := reflect.TypeFor[leanReviewC128]()
	type pair = [2]uint64
	cases := []struct {
		input, stored pair
		source        reflect.Kind
		target        reflect.Type
		mode          int
		flags         uint
		nan           uint
	}{
		{pair{0x3f800001, 0xc0000000}, pair{0x3ff0000020000000, 0xc000000000000000}, reflect.Complex64, wide, 0, 144, 0},
		{pair{1, 0x80000001}, pair{0x36a0000000000000, 0xb6a0000000000000}, reflect.Complex64, wide, 1, 176, 0},
		{pair{0xff812345, 0x3f800000}, pair{0, 0x3ff0000000000000}, reflect.Complex64, wide, 2, 176, 1},
		{pair{0xff800000, 0x80000000}, pair{0xfff0000000000000, 0x8000000000000000}, reflect.Complex64, wide, 0, 144, 0},
		{pair{0x7f7fffff, 0x80000001}, pair{0x7f7fffff, 0x80000001}, reflect.Complex64, narrow, 2, 175, 0},
		{pair{0x3f800001, 0x7fc00010}, pair{0x3f800001, 0}, reflect.Complex64, narrow, 1, 175, 2},
		{pair{0x3ff0000010000000, 0x3ff0000030000000}, pair{0x3f800000, 0x3f800002}, reflect.Complex128, narrow, 0, 143, 0},
		{pair{0xb690000000000000, 0x3690000000000001}, pair{0x80000000, 1}, reflect.Complex128, narrow, 1, 175, 0},
		{pair{0x47efffffefffffff, 0x47effffff0000000}, pair{0x7f7fffff, 0x7f800000}, reflect.Complex128, narrow, 2, 175, 0},
		{pair{0xfff000000000002a, 0x8000000000000000}, pair{0, 0x80000000}, reflect.Complex128, narrow, 0, 143, 1},
		{pair{0xfff000000000002a, 0x7ff0000000000042}, pair{0xfff000000000002a, 0x7ff0000000000042}, reflect.Complex128, wide, 2, 176, 0},
		{pair{0x8000000000000000, 1}, pair{0x8000000000000000, 1}, reflect.Complex128, wide, 1, 176, 0},
	}
	var rows strings.Builder
	for i, c := range cases {
		var source reflect.Value
		if c.source == reflect.Complex64 {
			v := leanReviewC64(complex(math.Float32frombits(uint32(c.input[0])), math.Float32frombits(uint32(c.input[1]))))
			source = reflect.ValueOf(&v).Elem()
			switch c.mode {
			case 1:
				source = reflect.ValueOf(&struct{ hidden leanReviewC64 }{v}).Elem().Field(0)
			case 2:
				source = reflect.ValueOf(&struct{ leanReviewC64 }{v}).Elem().Field(0)
			}
		} else {
			v := leanReviewC128(complex(math.Float64frombits(c.input[0]), math.Float64frombits(c.input[1])))
			source = reflect.ValueOf(&v).Elem()
			switch c.mode {
			case 1:
				source = reflect.ValueOf(&struct{ hidden leanReviewC128 }{v}).Elem().Field(0)
			case 2:
				source = reflect.ValueOf(&struct{ leanReviewC128 }{v}).Elem().Field(0)
			}
		}
		result, flags, stored := reflect.GoLeanCvtComplex(source, c.target)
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
				var value float64
				if c.target == narrow {
					value = float64(math.Float32frombits(uint32(stored[j])))
				} else {
					value = math.Float64frombits(stored[j])
				}
				if !math.IsNaN(value) {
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
		fmt.Fprintf(&rows, "%d %d %d %d %d %d|%d %d %s %s\n", i+20, ro, c.source, c.target.Size(),
			c.input[0], c.input[1], i+20, c.flags, want[0], want[1])
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_CVT_COMPLEX"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
