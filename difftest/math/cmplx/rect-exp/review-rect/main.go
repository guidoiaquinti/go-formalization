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
	cases := []struct{ radius, theta, real, imaginary float64 }{
		{0, negativeZero, 0, negativeZero},
		{negativeZero, negativeZero, negativeZero, 0},
		{-2, 0x1p-40, -2, -0x1p-39},
		{2, -0x1p-40, 2, -0x1p-39},
		{-infinity, negativeZero, -infinity, nan},
		{-infinity, 0x1p-40, -infinity, -infinity},
		{nan, 0, nan, nan},
		{2, infinity, nan, nan},
	}
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		result := cmplx.Rect(c.radius, c.theta)
		wants[i] = word(c.real) + " " + word(c.imaginary)
		if got := word(real(result)) + " " + word(imag(result)); got != wants[i] {
			log.Fatalf("Go Rect case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, bit(arm), bit(expFused), bit(trigFused),
			math.Float64bits(c.radius), math.Float64bits(c.theta))
	}
	for i, got := range check.LeanRows("godiff-cmplx-rect-exp", len(cases), strings.NewReader(input.String())) {
		rect, _, ok := strings.Cut(got, " | ")
		if !ok || rect != wants[i] {
			log.Fatalf("Lean Rect case %d got %q, want %q", i, rect, wants[i])
		}
	}
}
