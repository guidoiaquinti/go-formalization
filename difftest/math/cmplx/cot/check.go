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
	contract := flag.Bool("contract", false, "check finite saturation on the imaginary axis")
	flag.Parse()
	if *contract {
		failed := false
		for _, y := range []float64{-360, 360} {
			got := cmplx.Cot(complex(0, y))
			want := complex(0, -1/math.Tanh(y))
			fmt.Printf("Cot(0%+gi) = %v; want %v\n", y, got, want)
			failed = failed || got != want
		}
		if failed {
			log.Fatal("complex cotangent contract disagrees with Go")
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
		z := complex(math.Float64frombits(re), math.Float64frombits(im))
		got := cmplx.Cot(z)
		if z == 0 && got != cmplx.Inf() {
			log.Fatalf("Cot(%v) = %v, want complex infinity", z, got)
		}
		fmt.Fprintln(&input, bit(arm), bit(exponential), bit(trig), re, im)
		cases = append(cases, [2]uint64{re, im})
		expected = append(expected, words(got))
	}
	boundaries := binary64.Boundaries()
	for _, x := range []float64{-360, 360, -math.Pi, math.Pi, math.Nextafter(math.Pi, 0), math.Nextafter(math.Pi, math.Inf(1)), 0x1p30} {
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
	for i, got := range check.LeanRows("godiff-cmplx-cot", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d (%#x): Lean returned %q, want %q", i, cases[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Cot cases matched\n", len(expected))
}
