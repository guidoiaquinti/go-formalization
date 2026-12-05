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

func observe(base, exponent complex128) (out string) {
	defer func() {
		if panicValue := recover(); panicValue != nil {
			if panicValue != "not reached" {
				panic(panicValue)
			}
			out = fmt.Sprint("panic: ", panicValue)
		}
	}()
	return words(cmplx.Pow(base, exponent))
}

func main() {
	contract := flag.Bool("contract", false, "probe whether a mixed NaN/infinity exponent panics")
	flag.Parse()
	if *contract {
		failed := false
		for _, sign := range []int{-1, 1} {
			exponent := complex(math.NaN(), math.Inf(sign))
			got := observe(0, exponent)
			fmt.Printf("Pow(0, %v) = %s\n", exponent, got)
			failed = failed || got != words(cmplx.NaN())
		}
		if failed {
			log.Fatal("zero-base NaN exponent did not return NaN")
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
	var cases [][4]uint64
	appendCase := func(xr, xi, yr, yi uint64) {
		x := complex(math.Float64frombits(xr), math.Float64frombits(xi))
		y := complex(math.Float64frombits(yr), math.Float64frombits(yi))
		got := observe(x, y)
		if x == 0 && real(y) == 0 && !cmplx.IsNaN(y) && got != words(1) {
			log.Fatalf("Pow(%v, %v) = %s, want 1+0i", x, y, got)
		}
		fmt.Fprintln(&input, bit(arm), bit(exponential), bit(trig), xr, xi, yr, yi)
		cases = append(cases, [4]uint64{xr, xi, yr, yi})
		expected = append(expected, got)
	}
	boundaries := binary64.Boundaries()
	anchors := []float64{0, math.Copysign(0, -1), 1, -1, 0.5, -0.5, 2, -2, math.Inf(1), math.NaN()}
	for _, base := range []complex128{0, complex(0, math.Copysign(0, -1)), complex(math.Copysign(0, -1), 0), complex(math.Copysign(0, -1), math.Copysign(0, -1)), 1, -1, 1i, -1i, 1 + 1i, cmplx.Inf(), cmplx.NaN()} {
		for _, yr := range boundaries {
			for _, yi := range anchors {
				appendCase(math.Float64bits(real(base)), math.Float64bits(imag(base)), yr, math.Float64bits(yi))
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			moderate := func() uint64 { return math.Float64bits(16*random.Float64() - 8) }
			xr, xi, yr, yi := moderate(), moderate(), moderate(), moderate()
			switch i % 4 {
			case 1:
				yi = random.Uint64() & (1 << 63)
			case 2:
				xr, xi = random.Uint64()&(1<<63), random.Uint64()&(1<<63)
				yr, yi = random.Uint64(), random.Uint64()
			case 3:
				xi = random.Uint64() & (1 << 63)
			}
			appendCase(xr, xi, yr, yi)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-pow", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case %d (%#x): Lean returned %q, want %q", i, cases[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex Pow cases matched\n", len(expected))
}
