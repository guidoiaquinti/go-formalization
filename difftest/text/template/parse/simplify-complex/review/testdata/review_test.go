package parse

import (
	"math"
	"testing"
)

func TestGoLeanSimplifyComplexReview(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	cases := []struct {
		name      string
		value     complex128
		wantFloat bool
		wantInt   bool
		wantUint  bool
		intValue  int64
		uintValue uint64
		floatBits uint64
	}{
		{"negative integer", complex(-1, negativeZero), true, true, false, -1, 23, math.Float64bits(-1)},
		{"signed zero", complex(negativeZero, 0), true, true, true, 0, 0, math.Float64bits(negativeZero)},
		{"nonreal", 1 + 2i, false, true, true, 17, 23, math.Float64bits(8)},
		{"nan real", complex(math.NaN(), 0), true, false, false, 17, 23, math.Float64bits(math.NaN())},
	}
	var coupledFlags, clearStale int
	for _, c := range cases {
		n := NumberNode{IsInt: true, IsUint: true, IsFloat: true, IsComplex: true,
			Int64: 17, Uint64: 23, Float64: 8, Complex128: c.value, Text: "input"}
		n.simplifyComplex()
		if n.IsFloat != c.wantFloat || n.IsInt != c.wantInt || n.IsUint != c.wantUint ||
			n.Int64 != c.intValue || n.Uint64 != c.uintValue ||
			math.Float64bits(n.Float64) != c.floatBits || !n.IsComplex || n.Text != "input" ||
			math.Float64bits(real(n.Complex128)) != math.Float64bits(real(c.value)) ||
			math.Float64bits(imag(n.Complex128)) != math.Float64bits(imag(c.value)) {
			t.Errorf("%s: unexpected simplified node %+v", c.name, n)
		}
		if c.wantFloat && c.wantUint != c.wantInt {
			coupledFlags++
		}
		if !c.wantFloat && (c.wantInt || c.wantUint || c.intValue != 0 || c.uintValue != 0) {
			clearStale++
		}
	}
	if coupledFlags != 1 || clearStale != 1 {
		t.Fatalf("mutant mismatches = %d/%d, want 1/1", coupledFlags, clearStale)
	}
}
