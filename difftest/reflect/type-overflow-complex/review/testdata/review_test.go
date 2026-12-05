package reflect_test

import (
	"math"
	"reflect"
	"testing"
)

type overflowComplexReviewNarrow complex64

func TestGoLeanReviewOverflowComplex(t *testing.T) {
	narrow := reflect.TypeFor[overflowComplexReviewNarrow]()
	wide := reflect.TypeFor[complex128]()
	maximum := float64(math.MaxFloat32)
	next := math.Nextafter(maximum, math.Inf(1))
	cases := []struct {
		input complex128
		want  bool
	}{
		{complex(next, math.NaN()), true},
		{complex(math.Inf(-1), -next), true},
		{complex(-next, next), true},
		{complex(maximum, -maximum), false},
		{complex(math.NaN(), math.Inf(1)), false},
	}
	for i, c := range cases {
		if got := reflect.GoLeanRtypeOverflowComplex(narrow, c.input); got != c.want {
			t.Fatalf("case %d: complex64 overflow %t, want %t", i, got, c.want)
		}
		if reflect.GoLeanRtypeOverflowComplex(wide, c.input) {
			t.Fatalf("case %d: complex128 overflowed", i)
		}
	}
	func() {
		defer func() {
			if got := recover(); got != "reflect: OverflowComplex of non-complex type float64" {
				t.Fatalf("unexpected panic: %v", got)
			}
		}()
		reflect.GoLeanRtypeOverflowComplex(reflect.TypeFor[float64](), 0)
	}()
	t.Log("11 cases passed; AND disagrees on two asymmetric inputs, ignoring either component disagrees on one")
}
