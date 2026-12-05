package reflect_test

import (
	"math"
	"reflect"
	"testing"
)

type overflowReviewSigned16 int16

func TestGoLeanReviewOverflow(t *testing.T) {
	cases := []struct {
		typ              reflect.Type
		minimum, maximum int64
	}{
		{reflect.TypeFor[int8](), math.MinInt8, math.MaxInt8},
		{reflect.TypeFor[overflowReviewSigned16](), math.MinInt16, math.MaxInt16},
		{reflect.TypeFor[int32](), math.MinInt32, math.MaxInt32},
		{reflect.TypeFor[int64](), math.MinInt64, math.MaxInt64},
	}
	count := 0
	for _, c := range cases {
		check := func(input int64, want bool) {
			t.Helper()
			if got := reflect.GoLeanRtypeOverflowInt(c.typ, input); got != want {
				t.Fatalf("%v at %d: overflow %t, want %t", c.typ, input, got, want)
			}
			count++
		}
		check(c.minimum, false)
		check(c.maximum, false)
		if c.minimum != math.MinInt64 {
			check(c.minimum-1, true)
			check(c.maximum+1, true)
		}
	}
	func() {
		defer func() {
			if got := recover(); got != "reflect: OverflowInt of non-int type uint8" {
				t.Fatalf("unexpected panic: %v", got)
			}
		}()
		reflect.GoLeanRtypeOverflowInt(reflect.TypeFor[uint8](), 127)
	}()
	t.Logf("%d cases passed; a one-bit width reduction rejects both fitting endpoints at each width", count+1)
}
