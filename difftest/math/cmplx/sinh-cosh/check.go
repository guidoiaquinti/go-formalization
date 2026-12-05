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

func sinhCoshSpec(x, y float64) (complex128, complex128) {
	nonfiniteImag := math.IsInf(y, 0) || math.IsNaN(y)
	if x == 0 && nonfiniteImag {
		return complex(x, math.NaN()), complex(math.NaN(), x*math.Copysign(0, y))
	}
	if math.IsInf(x, 0) {
		switch {
		case y == 0:
			return complex(x, y), complex(math.Inf(1), y*math.Copysign(0, x))
		case nonfiniteImag:
			return complex(x, math.NaN()), complex(math.Inf(1), math.NaN())
		}
	}
	if y == 0 && math.IsNaN(x) {
		return complex(math.NaN(), y), complex(math.NaN(), y)
	}

	s, c := math.Sincos(y)
	var sh, ch float64
	if math.Abs(x) <= 0.5 {
		sh, ch = math.Sinh(x), math.Cosh(x)
	} else {
		e := math.Exp(x)
		half, reciprocal := 0.5*e, 0.5/e
		sh, ch = half-reciprocal, half+reciprocal
	}
	return complex(c*sh, s*ch), complex(c*ch, s*sh)
}

// On the real axis the imaginary component is zero. At |x|=710, the
// dominant half-exponential is finite and the reciprocal cannot affect
// binary64 finiteness or sign. Compare this contract independently of
// the pinned operation order used by the differential model.
func checkOverflowContract() bool {
	halfExp := math.Exp(710 - math.Ln2)
	if math.IsInf(halfExp, 0) || math.IsNaN(halfExp) {
		log.Fatalf("independent half exponential was not finite: %v", halfExp)
	}
	failed := false
	for _, x := range []float64{710, -710} {
		z := complex(x, 0)
		for _, test := range []struct {
			name string
			got  complex128
			want float64
		}{
			{"Sinh", cmplx.Sinh(z), math.Copysign(halfExp, x)},
			{"Cosh", cmplx.Cosh(z), halfExp},
		} {
			r, i := real(test.got), imag(test.got)
			matched := !math.IsInf(r, 0) && !math.IsNaN(r) && math.Signbit(r) == math.Signbit(test.want) && i == 0
			fmt.Printf("%s(%g+0i) = (%#016x, %#016x); expect finite real near %g and zero imaginary; matched=%t\n",
				test.name, x, math.Float64bits(r), math.Float64bits(i), test.want, matched)
			failed = failed || !matched
		}
	}
	return !failed
}

func main() {
	contract := flag.Bool("contract", false, "compare the overflow witness with real-axis finiteness")
	flag.Parse()
	if *contract {
		if !checkOverflowContract() {
			log.Fatal("complex hyperbolic real-axis contract disagrees with Go")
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
	appendCase := func(re, im uint64) {
		x, y := math.Float64frombits(re), math.Float64frombits(im)
		sinh, cosh := sinhCoshSpec(x, y)
		want := words(sinh) + " | " + words(cosh)
		z := complex(x, y)
		got := words(cmplx.Sinh(z)) + " | " + words(cmplx.Cosh(z))
		if got != want {
			log.Fatalf("input (%#x, %#x): Go returned %s, want %s", re, im, got, want)
		}
		fmt.Fprintln(&input, bit(arm), bit(exponential), bit(trig), re, im)
		expected = append(expected, want)
	}
	boundaries := binary64.Boundaries()
	for _, value := range []float64{-745, -710, -709, -2, math.Nextafter(-0.5, -1), -0.5, math.Nextafter(-0.5, 0), math.Nextafter(0.5, 0), 0.5, math.Nextafter(0.5, 1), 2, 709, 710, math.Pi, math.Pi / 2, 0x1p30} {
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
	for i, got := range check.LeanRows("godiff-cmplx-sinh-cosh", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Sinh and Cosh profiles matched\n", len(expected))
}
