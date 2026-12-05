package reflect_test

import (
	"math"
	"reflect"
	"testing"
)

type overflowFloatReviewNarrow float32

func TestGoLeanReviewOverflowFloat(t *testing.T) {
	narrow := reflect.TypeFor[overflowFloatReviewNarrow]()
	wide := reflect.TypeFor[float64]()
	max := float64(math.MaxFloat32)
	cases := []struct {
		input float64
		want  bool
	}{
		{math.Nextafter(max, 0), false},
		{max, false},
		{math.Nextafter(max, math.Inf(1)), true},
		{math.MaxFloat64, true},
		{math.Inf(1), false},
		{math.NaN(), false},
	}
	for _, c := range cases {
		for _, sign := range []float64{-1, 1} {
			value := math.Copysign(c.input, sign)
			if got := reflect.GoLeanRtypeOverflowFloat(narrow, value); got != c.want {
				t.Fatalf("float32 %#016x: overflow %t, want %t", math.Float64bits(value), got, c.want)
			}
			if reflect.GoLeanRtypeOverflowFloat(wide, value) {
				t.Fatalf("float64 %#016x overflowed", math.Float64bits(value))
			}
		}
	}
	func() {
		defer func() {
			if got := recover(); got != "reflect: OverflowFloat of non-float type int32" {
				t.Fatalf("unexpected panic: %v", got)
			}
		}()
		reflect.GoLeanRtypeOverflowFloat(reflect.TypeFor[int32](), max)
	}()
	t.Log("25 cases passed; inclusive MaxFloat32 rejects on both signs and accepting nonfinite rejects on infinity and NaN")
}
