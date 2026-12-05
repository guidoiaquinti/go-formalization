package reflect_test

import (
	"math"
	"reflect"
	"testing"
)

type overflowReviewUnsigned16 uint16

func TestGoLeanReviewOverflow(t *testing.T) {
	cases := []struct {
		typ     reflect.Type
		maximum uint64
	}{
		{reflect.TypeFor[uint8](), math.MaxUint8},
		{reflect.TypeFor[overflowReviewUnsigned16](), math.MaxUint16},
		{reflect.TypeFor[uint32](), math.MaxUint32},
		{reflect.TypeFor[uint64](), math.MaxUint64},
	}
	count := 0
	for _, c := range cases {
		check := func(input uint64, want bool) {
			t.Helper()
			if got := reflect.GoLeanRtypeOverflowUint(c.typ, input); got != want {
				t.Fatalf("%v at %d: overflow %t, want %t", c.typ, input, got, want)
			}
			count++
		}
		check(0, false)
		check(c.maximum, false)
		if c.maximum != math.MaxUint64 {
			check(c.maximum+1, true)
		}
	}
	func() {
		defer func() {
			if got := recover(); got != "reflect: OverflowUint of non-uint type int8" {
				t.Fatalf("unexpected panic: %v", got)
			}
		}()
		reflect.GoLeanRtypeOverflowUint(reflect.TypeFor[int8](), 127)
	}()
	t.Logf("%d cases passed; a one-bit width reduction rejects the fitting upper endpoint at each width", count+1)
}
