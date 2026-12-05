package cmplx

import (
	"math"
	"testing"
)

func TestGoLeanTangentIndependent(t *testing.T) {
	t.Run("angle reduction", func(t *testing.T) {
		zero := math.Copysign(0, -1)
		tiny := math.SmallestNonzeroFloat64
		if reduced := reducePi(zero); !math.Signbit(reduced) || reduced != 0 {
			t.Fatalf("reducePi(-0) = %g (%#x)", reduced, math.Float64bits(reduced))
		}
		if reduced := reducePi(tiny); reduced != tiny {
			t.Fatalf("reducePi(min subnormal) = %#x", math.Float64bits(reduced))
		}
		const cutoff = 1 << 30
		for _, x := range []float64{
			math.Nextafter(math.Pi/2, 0), math.Nextafter(math.Pi/2, math.Inf(1)),
			math.Nextafter(cutoff, 0), cutoff, math.Nextafter(cutoff, math.Inf(1)),
			math.Ldexp(1.21875, 996),
		} {
			r := reducePi(x)
			s, c := math.Sincos(x)
			rs, rc := math.Sincos(2 * r)
			if math.IsNaN(r) || math.Abs(r) > math.Pi/2+2e-15 ||
				math.Abs(rs-2*s*c) > 3e-15 || math.Abs(rc-(c*c-s*s)) > 3e-15 {
				t.Fatalf("reducePi(%x) = %g violates the centered modulo-pi result", x, r)
			}
		}
	})
	t.Run("nonzero series", func(t *testing.T) {
		for _, f := range []struct {
			x, y float64
			sine float64
		}{
			{0.125, 0, math.Sin(0.125)},
			{0, 0.125, 0},
			{0.1875, 0.03125, math.Sin(0.1875)},
			{math.Pi / 2, 0x1p-25, math.Cos(math.Pi / 2)},
		} {
			h := math.Sinh(f.y)
			want := 2 * (f.sine*f.sine + h*h)
			got := tanSeries(complex(f.x, f.y))
			if math.IsNaN(got) || math.Abs(got-want) > 4e-15*want {
				t.Fatalf("tanSeries(%g+%gi) = %g, stable reference %g", f.x, f.y, got, want)
			}
			if other := tanSeries(complex(-f.x, -f.y)); math.Float64bits(other) != math.Float64bits(got) {
				t.Fatalf("tanSeries changed from %g to %g when both signs changed", got, other)
			}
		}
	})
}
