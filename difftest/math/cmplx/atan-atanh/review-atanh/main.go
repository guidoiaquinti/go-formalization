package main

import (
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/cmplxprofile"
)

func word(x float64) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	return strconv.FormatUint(math.Float64bits(x), 10)
}

func words(re, im float64) string { return word(re) + " " + word(im) }

func flipSign(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) ^ (1 << 63))
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	arm, _, fused, err := cmplxprofile.Native()
	if err != nil {
		log.Fatal(err)
	}
	negativeZero := math.Copysign(0, -1)
	infinity := math.Inf(1)
	nan := math.NaN()
	cases := []struct{ re, im, real, imaginary float64 }{
		{0, 0, 0, 0},
		{negativeZero, negativeZero, negativeZero, negativeZero},
		{0, negativeZero, 0, negativeZero},
		{negativeZero, 0, negativeZero, 0},
		{0.25, negativeZero, math.Atanh(0.25), negativeZero},
		{-0.75, 0, math.Atanh(-0.75), 0},
		{negativeZero, 2, negativeZero, math.Atan(2)},
		{0, -2, 0, math.Atan(-2)},
		{1, negativeZero, infinity, negativeZero},
		{-1, 0, -infinity, 0},
		{0.25, -infinity, 0, -math.Pi / 2},
		{-0.25, infinity, negativeZero, math.Pi / 2},
		{nan, 0.25, nan, nan},
	}
	var input strings.Builder
	var wants []string
	appendCase := func(re, im float64, want string) {
		got := cmplx.Atanh(complex(re, im))
		if actual := words(real(got), imag(got)); actual != want {
			log.Fatalf("Go Atanh(%g,%g) = %q, want %q", re, im, actual, want)
		}
		fmt.Fprintln(&input, bit(arm), bit(fused), math.Float64bits(re), math.Float64bits(im))
		wants = append(wants, want)
	}
	for _, c := range cases {
		appendCase(c.re, c.im, words(c.real, c.imaginary))
	}
	for _, z := range []complex128{complex(0.25, 0.75), complex(-0.5, -0.125)} {
		x, y := real(z), imag(z)
		a := cmplx.Atan(complex(flipSign(y), x))
		appendCase(x, y, words(imag(a), flipSign(real(a))))
		// Independent finite expression away from branch cuts and poles.
		up := (1+x)*(1+x) + y*y
		down := (1-x)*(1-x) + y*y
		wantRe := math.Log(up/down) / 4
		wantIm := math.Atan2(2*y, 1-x*x-y*y) / 2
		got := cmplx.Atanh(z)
		if !(math.Abs(real(got)-wantRe) <= 2e-15 && math.Abs(imag(got)-wantIm) <= 2e-15) {
			log.Fatalf("Atanh(%v) = %v, want approximately (%g,%g)", z, got, wantRe, wantIm)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-atan-atanh", len(wants), strings.NewReader(input.String())) {
		_, result, ok := strings.Cut(got, " | ")
		if !ok || result != wants[i] {
			log.Fatalf("Lean Atanh case %d got %q, want %q", i, result, wants[i])
		}
	}
}
