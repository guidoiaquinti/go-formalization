package main

import (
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

func expSpec(x, y, sine, cosine float64) complex128 {
	switch {
	case y == 0 && (math.IsInf(x, 1) || math.IsNaN(x)):
		return complex(math.Exp(x), y)
	case (math.IsInf(y, 0) || math.IsNaN(y)) && math.IsInf(x, 0):
		if math.Signbit(x) {
			return complex(0, math.Copysign(0, y))
		}
		return complex(math.Inf(1), math.NaN())
	default:
		r := math.Exp(x)
		return complex(r*cosine, r*sine)
	}
}

func sinCosSpec(x, y float64) (complex128, complex128) {
	nonfiniteReal := math.IsInf(x, 0) || math.IsNaN(x)
	if y == 0 && nonfiniteReal {
		return complex(math.NaN(), y), complex(math.NaN(), -y*math.Copysign(0, x))
	}
	if math.IsInf(y, 0) {
		switch {
		case x == 0:
			return complex(x, y), complex(math.Inf(1), -x*math.Copysign(0, y))
		case nonfiniteReal:
			return complex(math.NaN(), y), complex(math.Inf(1), math.NaN())
		}
	}
	if x == 0 && math.IsNaN(y) {
		return complex(x, y), complex(math.NaN(), 0)
	}

	s, c := math.Sincos(x)
	var sh, ch float64
	if math.Abs(y) <= 0.5 {
		sh, ch = math.Sinh(y), math.Cosh(y)
	} else {
		e := math.Exp(y)
		half, reciprocal := 0.5*e, 0.5/e
		sh, ch = half-reciprocal, half+reciprocal
	}
	return complex(s*ch, c*sh), complex(c*ch, -s*sh)
}

func main() {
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
	appendCase := func(re, im uint64) {
		x, y := math.Float64frombits(re), math.Float64frombits(im)
		sine, cosine := math.Sincos(y)
		sinWant, cosWant := sinCosSpec(x, y)
		want := words(complex(x*cosine, x*sine)) + " | " + words(expSpec(x, y, sine, cosine)) + " | " + words(sinWant) + " | " + words(cosWant)
		z := complex(x, y)
		got := words(cmplx.Rect(x, y)) + " | " + words(cmplx.Exp(z)) + " | " + words(cmplx.Sin(z)) + " | " + words(cmplx.Cos(z))
		if got != want {
			log.Fatalf("input (%#x, %#x): Go returned %s, want %s", re, im, got, want)
		}
		fmt.Fprintln(&input, bit(arm), bit(exponential), bit(trig), re, im)
		expected = append(expected, want)
	}
	boundaries := binary64.Boundaries()
	for _, value := range []float64{-745, -709, -2, 0.5, 2, 709, 710, math.Pi, math.Pi / 2, 0x1p30} {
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
				re, im = math.Float64bits(1500*random.Float64()-750), math.Float64bits(8*random.Float64()-4)
			case 2:
				re = math.Float64bits(8*random.Float64() - 4)
			case 3:
				im &= 1<<52 - 1
				im |= random.Uint64() & (1 << 63)
			}
			appendCase(re, im)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-rect-exp", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Rect, Exp, Sin and Cos profiles matched\n", len(expected))
}
