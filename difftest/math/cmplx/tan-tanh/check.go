package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/binary64"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/cmplxprofile"
)

func words(z complex128) string {
	observation := func(x float64) string {
		if math.IsNaN(x) {
			return "NaN"
		}
		return strconv.FormatUint(math.Float64bits(x), 10)
	}
	return observation(real(z)) + " " + observation(imag(z))
}

func tangentSpec(x, y float64, hyperbolic bool) complex128 {
	// Here x is the circular argument and y the hyperbolic argument.
	components := func(a, b float64) complex128 {
		if hyperbolic {
			return complex(b, a)
		}
		return complex(a, b)
	}
	switch {
	case math.IsInf(y, 0):
		sign := x
		if !math.IsInf(x, 0) && !math.IsNaN(x) {
			sign = math.Sin(2 * x)
		}
		return components(math.Copysign(0, sign), math.Copysign(1, y))
	case x == 0 && math.IsNaN(y):
		return components(x, y)
	}
	d := math.Cos(2*x) + math.Cosh(2*y)
	if !hyperbolic && math.Abs(d) < 0.25 {
		// Independent, cancellation-free denominator:
		// cos(2x)+cosh(2y) = 2*(cos(x)^2+sinh(y)^2).
		c, h := math.Cos(x), math.Sinh(y)
		d = 2 * (c*c + h*h)
	}
	if d == 0 {
		return cmplx.Inf()
	}
	return components(math.Sin(2*x)/d, math.Sinh(2*y)/d)
}

func verifyContract() bool {
	ok := true
	for _, x := range []float64{360, -360} {
		want := math.Tanh(x)
		for _, test := range []struct {
			label string
			got   complex128
			want  complex128
		}{
			{fmt.Sprintf("Tan(0%+gi)", x), cmplx.Tan(complex(0, x)), complex(0, want)},
			{fmt.Sprintf("Tanh(%g+0i)", x), cmplx.Tanh(complex(x, 0)), complex(want, 0)},
		} {
			passes := test.got == test.want
			fmt.Printf("%s = %v; want %v; matched=%t\n", test.label, test.got, test.want, passes)
			ok = ok && passes
		}
	}
	for _, y := range []float64{math.Pi / 2, -math.Pi / 2} {
		got := cmplx.Tanh(complex(0, y))
		want := complex(0, math.Tan(y))
		passes := real(got) == 0 && math.Abs(imag(got)/imag(want)-1) <= 1e-12
		fmt.Printf("Tanh(0%+gi) = %v; want near %v; matched=%t\n", y, got, want, passes)
		ok = ok && passes
	}
	return ok
}

func main() {
	contract := flag.Bool("contract", false, "check the finite-argument overflow and cancellation witnesses")
	flag.Parse()
	if *contract {
		if !verifyContract() {
			log.Fatal("complex tangent contract disagrees with Go")
		}
		return
	}
	arm, exponential, trig, err := cmplxprofile.Native()
	if err != nil {
		log.Fatal(err)
	}
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	var input strings.Builder
	var expected []string
	var cases [][2]uint64
	appendCase := func(re, im uint64) {
		x, y := math.Float64frombits(re), math.Float64frombits(im)
		z := complex(x, y)
		tan, tanh := cmplx.Tan(z), cmplx.Tanh(z)
		wantTan, wantTanh := tangentSpec(x, y, false), tangentSpec(y, x, true)
		nearPole := math.Abs(math.Cos(2*x)+math.Cosh(2*y)) < 0.25
		if !nearPole && words(tan) != words(wantTan) || words(tanh) != words(wantTanh) {
			log.Fatalf("input (%#x, %#x): Go returned (%v, %v), want (%v, %v)",
				re, im, tan, tanh, wantTan, wantTanh)
		}
		if nearPole && math.Abs(x) < 32 {
			for _, pair := range [][2]float64{{real(tan), real(wantTan)}, {imag(tan), imag(wantTan)}} {
				if math.IsNaN(pair[0]) || math.Abs(pair[0]-pair[1]) > 1e-12*math.Abs(pair[1])+math.SmallestNonzeroFloat64 {
					log.Fatalf("input (%#x, %#x): Tan=%v, cancellation-free reference=%v", re, im, tan, wantTan)
				}
			}
		}
		fmt.Fprintln(&input, bit(arm), bit(exponential), bit(trig), re, im)
		cases = append(cases, [2]uint64{re, im})
		expected = append(expected, words(tan)+" | "+words(wantTanh))
	}
	boundaries := binary64.Boundaries()
	for _, value := range []float64{-360, 360, -1, 1, -0.5, 0.5, -math.Pi / 2,
		math.Nextafter(-math.Pi/2, 0), math.Pi / 2, math.Nextafter(math.Pi/2, 0), math.Pi, 0x1p30} {
		boundaries = append(boundaries, math.Float64bits(value))
	}
	for _, re := range boundaries {
		for _, im := range boundaries {
			appendCase(re, im)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			re, im := random.Uint64(), random.Uint64()
			switch i % 4 {
			case 1:
				re, im = math.Float64bits(8*random.Float64()-4), math.Float64bits(8*random.Float64()-4)
			case 2:
				re = math.Float64bits(8*random.Float64() - 4)
			case 3:
				im &= 1<<52 - 1
				im |= random.Uint64() & (1 << 63)
			}
			appendCase(re, im)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-tan-tanh", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d (%#x, %#x): Lean returned %q, want %q", i, cases[i][0], cases[i][1], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Tan and Tanh profiles matched\n", len(expected))
}
