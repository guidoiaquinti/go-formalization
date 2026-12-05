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

type leanReviewInt8 int8
type leanReviewInt16 int16
type leanReviewInt32 int32
type leanReviewInt64 int64
type leanReviewUint8 uint8
type leanReviewUint16 uint16
type leanReviewUint32 uint32
type leanReviewUint64 uint64
type leanReviewUintptr uintptr

func TestGoLeanReviewMakeInt(t *testing.T) {
	nativeSigned, nativeUnsigned := "1", "1"
	if reflect.TypeFor[int]().Size() == 8 {
		nativeSigned, nativeUnsigned = "-9223372036854775807", "9223372036854775809"
	}
	cases := []struct {
		bits   uint64
		target reflect.Type
		mode   int
		want   string
		flags  uint
	}{
		{0x1234_5678_89ab_cd80, reflect.TypeFor[leanReviewInt8](), 0, "-128", 131},
		{0xffff_ffff_ffff_ff7f, reflect.TypeFor[int8](), 1, "127", 163},
		{0x0001_0000_0000_8000, reflect.TypeFor[leanReviewInt16](), 1, "-32768", 164},
		{0xffff_ffff_ffff_00ff, reflect.TypeFor[int16](), 0, "255", 132},
		{0x7fff_0000_8000_0000, reflect.TypeFor[leanReviewInt32](), 2, "-2147483648", 165},
		{0xa000_0000_7fff_ffff, reflect.TypeFor[int32](), 0, "2147483647", 133},
		{1 << 63, reflect.TypeFor[leanReviewInt64](), 2, "-9223372036854775808", 166},
		{math.MaxUint64, reflect.TypeFor[int64](), 0, "-1", 134},
		{0x8000_0000_0000_0001, reflect.TypeFor[int](), 1, nativeSigned, 162},
		{0xffff_ffff_ffff_ff80, reflect.TypeFor[leanReviewUint8](), 0, "128", 136},
		{0xffff_ffff_ffff_ffab, reflect.TypeFor[uint8](), 1, "171", 168},
		{0xffff_0000_0000_ff00, reflect.TypeFor[leanReviewUint16](), 1, "65280", 169},
		{0xffff_0000_8000_0000, reflect.TypeFor[leanReviewUint32](), 2, "2147483648", 170},
		{math.MaxUint64, reflect.TypeFor[leanReviewUint64](), 2, "18446744073709551615", 171},
		{0x8000_0000_0000_0001, reflect.TypeFor[uint](), 0, nativeUnsigned, 135},
		{0x8000_0000_0000_0001, reflect.TypeFor[leanReviewUintptr](), 1, nativeUnsigned, 172},
	}

	var rows strings.Builder
	for i, c := range cases {
		v := leanReviewInt64(11)
		source := reflect.ValueOf(&v).Elem()
		switch c.mode {
		case 1:
			source = reflect.ValueOf(&struct{ hidden leanReviewInt64 }{v}).Elem().Field(0)
		case 2:
			source = reflect.ValueOf(&struct{ leanReviewInt64 }{v}).Elem().Field(0)
		}
		result, flags := reflect.GoLeanMakeInt(source, c.bits, c.target)
		ro := 0
		if c.mode != 0 {
			ro = 1
		}
		var value string
		switch {
		case result.CanInt():
			value = strconv.FormatInt(result.Int(), 10)
		case result.CanUint():
			value = strconv.FormatUint(result.Uint(), 10)
		default:
			t.Fatalf("unexpected result kind %v", result.Kind())
		}
		if result.Type() != c.target || value != c.want || flags != c.flags ||
			result.CanInterface() != (ro == 0) || result.CanAddr() || result.CanSet() {
			t.Fatalf("word %#x target %v mode %d yielded %s as %v flags=%d, want %s flags=%d",
				c.bits, c.target, c.mode, value, result.Type(), flags, c.want, c.flags)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d|%d %d %s\n", i+20, ro, c.target.Kind(), c.target.Size(), c.bits,
			i+20, c.flags, c.want)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_MAKE_INT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
