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

func main() {
	contract := flag.Bool("contract", false, "check finite Asinh real-axis and Acosh imaginary-axis identities")
	flag.Parse()
	if *contract {
		failed := false
		for _, x := range []float64{1e8, 1e100, 1e200} {
			left, up := complex(-x, 0), complex(0, x)
			asinh, acosh := cmplx.Asinh(left), cmplx.Acosh(up)
			wantAsinh, wantAcosh := complex(math.Asinh(-x), 0), complex(math.Asinh(x), math.Pi/2)
			fmt.Printf("Asinh(%v) = %v; want %v; Acosh(%v) = %v; want %v\n", left, asinh, wantAsinh, up, acosh, wantAcosh)
			failed = failed || !(cmplx.Abs(asinh-wantAsinh) <= 1e-12 && cmplx.Abs(acosh-wantAcosh) <= 1e-12)
		}
		if failed {
			log.Fatal("complex inverse hyperbolic contract disagrees with Go")
		}
		return
	}
	arm, _, fused, err := cmplxprofile.Native()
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
		z := complex(math.Float64frombits(re), math.Float64frombits(im))
		asinh, acosh := cmplx.Asinh(z), cmplx.Acosh(z)
		if imag(z) == 0 && math.Abs(real(z)) <= 1 && words(asinh) != words(complex(math.Asinh(real(z)), imag(z))) {
			log.Fatalf("Asinh(%v) = %v, want the scalar real-axis shortcut", z, asinh)
		}
		if z == 0 && words(acosh) != words(complex(0, math.Copysign(math.Pi/2, imag(z)))) {
			log.Fatalf("Acosh(%v) = %v, want signed imaginary half-pi", z, acosh)
		}
		fmt.Fprintln(&input, bit(arm), bit(fused), re, im)
		cases = append(cases, [2]uint64{re, im})
		expected = append(expected, words(asinh)+" | "+words(acosh))
	}
	boundaries := binary64.Boundaries()
	for _, x := range []float64{-1, 1, math.Nextafter(1, 0), math.Nextafter(1, 2), 1e8, -1e8, 1e100, -1e100, 1e200, -1e200} {
		boundaries = append(boundaries, math.Float64bits(x))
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
				im &= (1<<52 - 1) | (1 << 63)
			}
			appendCase(re, im)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-asinh-acosh", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d (%#x): Lean returned %q, want %q", i, cases[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Asinh and Acosh cases matched\n", len(expected))
}
