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
type leanSourceF32 float32
type leanSourceF64 float64

func TestGoLeanReviewCvtFloat(t *testing.T) {
	narrow := reflect.TypeFor[leanReviewF32]()
	wide := reflect.TypeFor[leanReviewF64]()
	cases := []struct {
		input, stored uint64
		source        reflect.Kind
		target        reflect.Type
		mode          int
		flags         uint
		nan           bool
	}{
		{0x7f800001, 0x7f800001, reflect.Float32, narrow, 0, 141, false},
		{0xff812345, 0xff812345, reflect.Float32, narrow, 2, 173, false},
		{0x80000000, 0x80000000, reflect.Float32, narrow, 1, 173, false},
		{0x3f800001, 0x3ff0000020000000, reflect.Float32, wide, 0, 142, false},
		{0x80000001, 0xb6a0000000000000, reflect.Float32, wide, 1, 174, false},
		{0xff812345, 0, reflect.Float32, wide, 2, 174, true},
		{0x3ff0000010000000, 0x3f800000, reflect.Float64, narrow, 0, 141, false},
		{0x3ff0000030000000, 0x3f800002, reflect.Float64, narrow, 1, 173, false},
		{0xb690000000000000, 0x80000000, reflect.Float64, narrow, 2, 173, false},
		{0xfff000000000002a, 0, reflect.Float64, narrow, 0, 141, true},
		{0xfff000000000002a, 0xfff000000000002a, reflect.Float64, wide, 2, 174, false},
		{0x8000000000000000, 0x8000000000000000, reflect.Float64, wide, 1, 174, false},
	}
	var rows strings.Builder
	for i, c := range cases {
		var source reflect.Value
		if c.source == reflect.Float32 {
			v := leanSourceF32(math.Float32frombits(uint32(c.input)))
			source = reflect.ValueOf(&v).Elem()
			switch c.mode {
			case 1:
				source = reflect.ValueOf(&struct{ hidden leanSourceF32 }{v}).Elem().Field(0)
			case 2:
				source = reflect.ValueOf(&struct{ leanSourceF32 }{v}).Elem().Field(0)
			}
		} else {
			v := leanSourceF64(math.Float64frombits(c.input))
			source = reflect.ValueOf(&v).Elem()
			switch c.mode {
			case 1:
				source = reflect.ValueOf(&struct{ hidden leanSourceF64 }{v}).Elem().Field(0)
			case 2:
				source = reflect.ValueOf(&struct{ leanSourceF64 }{v}).Elem().Field(0)
			}
		}
		result, flags, stored := reflect.GoLeanCvtFloat(source, c.target)
		ro := 0
		if c.mode != 0 {
			ro = 1
		}
		want := strconv.FormatUint(c.stored, 10)
		matches := c.stored == stored
		if c.nan {
			want = "NaN"
			if c.target == narrow {
				matches = math.IsNaN(float64(math.Float32frombits(uint32(stored))))
			} else {
				matches = math.IsNaN(math.Float64frombits(stored))
			}
		}
		if result.Type() != c.target || !matches || flags != c.flags ||
			result.CanInterface() != (ro == 0) || result.CanAddr() || result.CanSet() {
			t.Fatalf("case %d: stored %#x type %v flags=%d, want %s type %v flags=%d",
				i, stored, result.Type(), flags, want, c.target, c.flags)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d|%d %d %s\n", i+20, ro, c.source, c.target.Size(),
			c.input, i+20, c.flags, want)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_CVT_FLOAT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
