package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/binary64"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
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

func sqrtSpec(x, y float64) complex128 {
	switch {
	case y == 0:
		switch {
		case x == 0:
			return complex(0, y)
		case x < 0:
			return complex(0, math.Copysign(math.Sqrt(-x), y))
		default:
			return complex(math.Sqrt(x), y)
		}
	case math.IsInf(y, 0):
		return complex(math.Inf(1), y)
	case x == 0:
		m := math.Sqrt(math.Abs(y) * 0.5)
		return complex(m, math.Copysign(m, y))
	}

	factor, scale := 0x1p54, 0x1p-27
	if math.Abs(x) > 4 || math.Abs(y) > 4 {
		factor, scale = 0.25, 2
	}
	a, b := factor*x, factor*y
	hypot := math.Hypot(a, b)
	major := math.Sqrt(0.5*hypot + 0.5*math.Abs(a))
	minor := scale * math.Abs((0.5*b)/major)
	major *= scale
	r, i := minor, major
	if a > 0 {
		r, i = major, minor
	}
	if b < 0 {
		i = -i
	}
	return complex(r, i)
}

func verifyContract() bool {
	satisfied := true
	// Scale before taking the square root to avoid halving the input
	// below the smallest positive subnormal.
	want := math.Ldexp(1, -537) / math.Sqrt2
	for _, y := range []float64{math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64} {
		z := cmplx.Sqrt(complex(0, y))
		re, im := real(z), imag(z)
		// sqrt(2)/2 can be rounded differently by the reference operations.
		// Both neighboring words establish the nonzero magnitude and sign.
		near := func(value float64) bool {
			return math.Nextafter(want, 0) <= value && value <= math.Nextafter(want, math.Inf(1))
		}
		matches := near(re) && near(math.Abs(im)) && math.Signbit(im) == math.Signbit(y)
		fmt.Printf("Sqrt(0%+gi) = (%#016x, %#016x); expect components of magnitude near %.17g and matching imaginary sign; matched=%t\n",
			y, math.Float64bits(re), math.Float64bits(im), want, matches)
		satisfied = satisfied && matches
	}
	y := -math.SmallestNonzeroFloat64
	z := cmplx.Sqrt(complex(8, y))
	im := imag(z)
	signMatches := im == 0 && math.Signbit(im)
	fmt.Printf("Sqrt(8%+gi) = (%#016x, %#016x); expect negative zero imaginary; matched=%t\n",
		y, math.Float64bits(real(z)), math.Float64bits(im), signMatches)
	satisfied = satisfied && signMatches
	return satisfied
}

func main() {
	contract := flag.Bool("contract", false, "check the smallest-subnormal underflow and sign witnesses")
	flag.Parse()
	if *contract {
		if !verifyContract() {
			log.Fatal("complex square-root underflow and sign contract disagrees with Go")
		}
		return
	}
	hypotFused, sqrtFused := 0, 0
	switch runtime.GOARCH {
	case "arm64":
		hypotFused, sqrtFused = 1, 1
	case "amd64":
		info, ok := debug.ReadBuildInfo()
		if !ok {
			log.Fatal("cannot determine Sqrt build profile")
		}
		for _, setting := range info.Settings {
			if setting.Key == "GOAMD64" && (setting.Value == "v3" || setting.Value == "v4") {
				sqrtFused = 1
			}
		}
	default:
		log.Fatalf("unmodeled Hypot architecture %s", runtime.GOARCH)
	}
	var input strings.Builder
	var expected []string
	appendCase := func(re, im uint64) {
		x, y := math.Float64frombits(re), math.Float64frombits(im)
		want := words(sqrtSpec(x, y))
		if got := words(cmplx.Sqrt(complex(x, y))); got != want {
			log.Fatalf("input (%#x, %#x): Go returned %q, want %q", re, im, got, want)
		}
		fmt.Fprintln(&input, hypotFused, sqrtFused, re, im)
		expected = append(expected, want)
	}
	boundaries := binary64.Boundaries()
	for _, center := range []float64{-4, -1, 1, 4, 8} {
		for _, x := range []float64{math.Nextafter(center, math.Inf(-1)), center, math.Nextafter(center, math.Inf(1))} {
			boundaries = append(boundaries, math.Float64bits(x))
		}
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
				re, im = math.Float64bits(10*random.Float64()-5), math.Float64bits(10*random.Float64()-5)
			case 2:
				re &= (1<<52 - 1) | (1 << 63)
			case 3:
				im &= (1<<52 - 1) | (1 << 63)
			}
			appendCase(re, im)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-sqrt", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Sqrt profiles matched\n", len(expected))
}
