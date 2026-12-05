package runtime_test

import (
	"math"
	"runtime"
	"testing"
)

func TestGoLeanPrintComplex128Review(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	cases := []struct {
		real, imaginary float64
		want            string
	}{
		{0, 0, "(0+0i)"},
		{1.5, 2.25, "(1.5+2.25i)"},
		{1.5, -2.25, "(1.5-2.25i)"},
		{negativeZero, negativeZero, "(-0-0i)"},
		{1, math.Inf(1), "(1+Infi)"},
		{1, math.Inf(-1), "(1-Infi)"},
		{1, math.NaN(), "(1+NaNi)"},
		{math.Nextafter(1, 2), 0, "(1.0000000000000002+0i)"},
	}
	for _, c := range cases {
		if got := runtime.CaptureGoLeanPrintComplex128(complex(c.real, c.imaginary)); got != c.want {
			t.Fatalf("printcomplex128(%g, %g) = %q, want %q", c.real, c.imaginary, got, c.want)
		}
	}
	t.Log("Eight complex128 controls passed for imaginary signs, signed zero, nonfinite components, and binary64 precision.")
}
