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
	contract := flag.Bool("contract", false, "check finite imaginary-axis inverse trig identities")
	flag.Parse()
	if *contract {
		failed := false
		for _, y := range []float64{1e8, 1e100, 1e200} {
			z := complex(0, y)
			asin, acos := cmplx.Asin(z), cmplx.Acos(z)
			wantAsin, wantAcos := complex(0, math.Asinh(y)), complex(math.Pi/2, -math.Asinh(y))
			fmt.Printf("Asin(%v) = %v; want %v; Acos(%v) = %v; want %v\n", z, asin, wantAsin, z, acos, wantAcos)
			failed = failed || math.IsNaN(imag(asin)) || math.IsNaN(imag(acos)) || math.Abs(imag(asin)-imag(wantAsin)) > 1e-12 ||
				math.Abs(imag(acos)-imag(wantAcos)) > 1e-12 || real(asin) != 0 || real(acos) != math.Pi/2
		}
		if failed {
			log.Fatal("complex inverse trigonometric contract disagrees with Go")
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
		asin, acos := cmplx.Asin(z), cmplx.Acos(z)
		if imag(z) == 0 && math.Abs(real(z)) <= 1 && words(asin) != words(complex(math.Asin(real(z)), imag(z))) {
			log.Fatalf("Asin(%v) = %v, want the scalar real-axis shortcut", z, asin)
		}
		if words(acos) != words(complex(math.Pi/2-real(asin), -imag(asin))) {
			log.Fatalf("Acos(%v) = %v, want rounded pi/2 - Asin(z)", z, acos)
		}
		fmt.Fprintln(&input, bit(arm), bit(fused), re, im)
		cases = append(cases, [2]uint64{re, im})
		expected = append(expected, words(asin)+" | "+words(acos))
	}
	boundaries := binary64.Boundaries()
	for _, x := range []float64{-1, 1, math.Nextafter(1, 0), math.Nextafter(1, 2), 1e8, 1e100, 1e200} {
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
	for i, got := range check.LeanRows("godiff-cmplx-asin-acos", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d (%#x): Lean returned %q, want %q", i, cases[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Asin and Acos cases matched\n", len(expected))
}
