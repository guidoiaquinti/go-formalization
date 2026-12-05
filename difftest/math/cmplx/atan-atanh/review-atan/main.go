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

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

// These finite points stay away from positive phase reduction and underflow
// and overflow, so this control can test the rounded arithmetic directly.
func finite(x, y float64, arm, fused bool) (float64, float64) {
	difference := float64(1 - float64(x*x))
	if arm {
		difference = math.FMA(-y, y, math.FMA(-x, x, 1))
	} else {
		difference = float64(difference - float64(y*y))
	}
	squares := func(offset float64) float64 {
		if arm {
			return math.FMA(x, x, float64(offset*offset))
		}
		if fused {
			return math.FMA(offset, offset, float64(x*x))
		}
		return float64(x*x) + float64(offset*offset)
	}
	return math.Atan2(2*x, difference) / 2, math.Log(squares(y+1)/squares(y-1)) / 4
}

func main() {
	arm, _, fused, err := cmplxprofile.Native()
	if err != nil {
		log.Fatal(err)
	}
	negativeZero := math.Copysign(0, -1)
	inf := math.Inf(1)
	nan := math.NaN()
	negativeNaN := math.Copysign(nan, -1)
	cases := []struct{ x, y, re, im float64 }{
		{0, negativeZero, 0, negativeZero},
		{negativeZero, 0, negativeZero, 0},
		{0.25, negativeZero, math.Atan(0.25), negativeZero},
		{negativeZero, 0.5, negativeZero, math.Atanh(0.5)},
		{negativeZero, -1, negativeZero, -inf},
		{0, 1, 0, inf},
		{0.25, -inf, math.Pi / 2, negativeZero},
		{-inf, negativeNaN, -math.Pi / 2, negativeZero},
		{nan, -inf, nan, negativeZero},
		{1, nan, nan, nan},
		{nan, 0, nan, 0},
		{math.SmallestNonzeroFloat64, -1, nan, nan},
	}
	var input strings.Builder
	var wants []string
	appendCase := func(x, y, re, im float64) {
		got := cmplx.Atan(complex(x, y))
		want := words(re, im)
		if actual := words(real(got), imag(got)); actual != want {
			log.Fatalf("Go Atan(%g,%g) = %q, want %q", x, y, actual, want)
		}
		fmt.Fprintln(&input, bit(arm), bit(fused), math.Float64bits(x), math.Float64bits(y))
		wants = append(wants, want)
	}
	for _, c := range cases {
		appendCase(c.x, c.y, c.re, c.im)
	}
	separatesFMA := false
	for _, z := range []complex128{
		complex(-0.25, 0.75), complex(-0.625, -0.8125), complex(0.125, -0.375),
		complex(-0.6, 0.8), complex(-0.71, 0.707107),
	} {
		x, y := real(z), imag(z)
		re, im := finite(x, y, arm, fused)
		appendCase(x, y, re, im)
		plainRe, plainIm := finite(x, y, false, false)
		separatesFMA = separatesFMA || words(re, im) != words(plainRe, plainIm)
	}
	if arm && !separatesFMA {
		log.Fatal("finite controls do not distinguish fused from separately rounded arithmetic")
	}
	for i, got := range check.LeanRows("godiff-cmplx-atan-atanh", len(wants), strings.NewReader(input.String())) {
		result, _, ok := strings.Cut(got, " | ")
		if !ok || result != wants[i] {
			log.Fatalf("Lean Atan case %d got %q, want %q", i, result, wants[i])
		}
	}
	fmt.Printf("Go and Lean Atan agree on %d independent branch controls.\n", len(wants))
}
