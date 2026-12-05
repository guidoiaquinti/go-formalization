package main

import (
	"fmt"
	"log"
	"math"
	"math/cmplx"
)

func closeTo(got, want complex128) bool {
	return cmplx.Abs(got-want) <= 2e-14*cmplx.Abs(want)
}

func exact(got, want complex128) bool {
	return math.Float64bits(real(got)) == math.Float64bits(real(want)) &&
		math.Float64bits(imag(got)) == math.Float64bits(imag(want))
}

func bothNaN(got, _ complex128) bool {
	return math.IsNaN(real(got)) && math.IsNaN(imag(got))
}

func main() {
	x, y := math.Pi/2, 1e-7
	cosine, sinh := math.Cos(x), math.Sinh(y)
	stableTan := complex(math.Sin(2*x), math.Sinh(2*y)) / complex(2*(cosine*cosine+sinh*sinh), 0)
	roundedTan := complex(math.Sin(2*x), math.Sinh(2*y)) / complex(math.Cos(2*x)+math.Cosh(2*y), 0)
	x, y = 1e-7, 2e-7
	sine, sinh := math.Sin(x), math.Sinh(y)
	stableCot := complex(math.Sin(2*x), -math.Sinh(2*y)) / complex(2*(sine*sine+sinh*sinh), 0)
	negNaN := math.Copysign(math.NaN(), -1)
	negZero := math.Copysign(0, -1)

	tests := []struct {
		name              string
		match             func(complex128, complex128) bool
		got, want, mutant complex128
	}{
		{"Tan near the pole", closeTo, cmplx.Tan(complex(math.Pi/2, 1e-7)), stableTan, roundedTan},
		{"Tan signed limit", exact, cmplx.Tan(complex(negNaN, math.Inf(-1))), complex(negZero, -1), complex(0, -1)},
		{"Tan finite circular signed limit", exact, cmplx.Tan(complex(-0.5, math.Inf(1))), complex(negZero, 1), complex(0, 1)},
		{"Tan unavailable denominator", bothNaN, cmplx.Tan(complex(math.Inf(1), 0)), cmplx.NaN(), cmplx.Inf()},
		{"Tanh rounded zero denominator", exact, cmplx.Tanh(complex(0, math.Pi/2)), cmplx.Inf(), complex(0, 1)},
		{"Tanh signed limit", exact, cmplx.Tanh(complex(math.Inf(-1), negNaN)), complex(-1, negZero), complex(-1, 0)},
		{"Tanh finite circular signed limit", exact, cmplx.Tanh(complex(math.Inf(1), -0.5)), complex(1, negZero), complex(1, 0)},
		{"Tanh unavailable denominator", bothNaN, cmplx.Tanh(complex(0, math.Inf(1))), cmplx.NaN(), cmplx.Inf()},
		{"Cot near zero", closeTo, cmplx.Cot(complex(x, y)), stableCot, cmplx.Conj(stableCot)},
		{"Cot zero denominator", exact, cmplx.Cot(0), cmplx.Inf(), 0},
		{"Cot unavailable denominator", bothNaN, cmplx.Cot(complex(math.Inf(1), 0)), cmplx.NaN(), cmplx.Inf()},
	}
	for _, test := range tests {
		if !test.match(test.got, test.want) || test.match(test.mutant, test.want) {
			log.Fatalf("%s: got %v, want %v, mutant %v", test.name, test.got, test.want, test.mutant)
		}
	}
	fmt.Printf("%d tangent controls passed and rejected their mutations\n", len(tests))
}
