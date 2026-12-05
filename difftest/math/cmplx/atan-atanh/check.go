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
	contract := flag.Bool("contract", false, "check finite points near the imaginary pole and at large real magnitudes")
	flag.Parse()
	if *contract {
		failed := false
		for _, x := range []float64{0x1p-30, -0x1p-30, 1e17, -1e17, 1e200, -1e200} {
			z, rotated := complex(x, 1), complex(1, -x)
			atan, atanh := cmplx.Atan(z), cmplx.Atanh(rotated)
			// Here y = 1. Cancel the two unit squares analytically and use
			// Hypot before forming the logarithm to keep both terms finite.
			want := complex(math.Copysign(math.Atan2(2, -math.Abs(x))/2, x), math.Log(math.Hypot(x, 2)/math.Abs(x))/2)
			wantAtanh := complex(imag(want), -real(want))
			fmt.Printf("Atan(%v) = %v; want %v; Atanh(%v) = %v; want %v\n", z, atan, want, rotated, atanh, wantAtanh)
			failed = failed || !(cmplx.Abs(atan-want) <= 1e-12 && cmplx.Abs(atanh-wantAtanh) <= 1e-12)
		}
		if failed {
			log.Fatal("complex inverse tangent contract disagrees with Go")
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
		atan, atanh := cmplx.Atan(z), cmplx.Atanh(z)
		if imag(z) == 0 && words(atan) != words(complex(math.Atan(real(z)), imag(z))) {
			log.Fatalf("Atan(%v) = %v, want the scalar real-axis shortcut", z, atan)
		}
		rotated := cmplx.Atan(complex(-imag(z), real(z)))
		if words(atanh) != words(complex(imag(rotated), -real(rotated))) {
			log.Fatalf("Atanh(%v) = %v, want -i*Atan(i*z)", z, atanh)
		}
		fmt.Fprintln(&input, bit(arm), bit(fused), re, im)
		cases = append(cases, [2]uint64{re, im})
		expected = append(expected, words(atan)+" | "+words(atanh))
	}
	boundaries := binary64.Boundaries()
	for _, x := range []float64{-1, 1, math.Nextafter(1, 0), math.Nextafter(1, 2), 0x1p-30, -0x1p-30, 1e17, -1e17, 1e200, -1e200} {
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
	for i, got := range check.LeanRows("godiff-cmplx-atan-atanh", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d (%#x): Lean returned %q, want %q", i, cases[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Atan and Atanh cases matched\n", len(expected))
}
