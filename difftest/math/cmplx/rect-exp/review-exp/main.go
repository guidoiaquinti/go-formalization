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

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	arm, expFused, trigFused, err := cmplxprofile.Native()
	if err != nil {
		log.Fatal(err)
	}
	negativeZero := math.Copysign(0, -1)
	infinity := math.Inf(1)
	nan := math.NaN()
	negativeNaN := math.Copysign(nan, -1)
	expOne := math.Exp(1)
	cases := []struct{ re, im, real, imaginary float64 }{
		{infinity, 0, infinity, 0},
		{infinity, negativeZero, infinity, negativeZero},
		{-infinity, infinity, 0, 0},
		{-infinity, -infinity, 0, negativeZero},
		{-infinity, nan, 0, 0},
		{-infinity, negativeNaN, 0, negativeZero},
		{infinity, negativeNaN, infinity, nan},
		{nan, negativeZero, nan, negativeZero},
		{-infinity, -0x1p-40, 0, negativeZero},
		{0, 0x1p-40, 1, 0x1p-40},
		{1, -0x1p-40, expOne, -math.Ldexp(expOne, -40)},
		{0, infinity, nan, nan},
	}
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		result := cmplx.Exp(complex(c.re, c.im))
		wants[i] = word(c.real) + " " + word(c.imaginary)
		if got := word(real(result)) + " " + word(imag(result)); got != wants[i] {
			log.Fatalf("Go Exp case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, bit(arm), bit(expFused), bit(trigFused),
			math.Float64bits(c.re), math.Float64bits(c.im))
	}
	for i, got := range check.LeanRows("godiff-cmplx-rect-exp", len(cases), strings.NewReader(input.String())) {
		parts := strings.Split(got, " | ")
		if len(parts) != 4 || parts[1] != wants[i] {
			log.Fatalf("Lean Exp case %d got %q, want %q", i, got, wants[i])
		}
	}
}
