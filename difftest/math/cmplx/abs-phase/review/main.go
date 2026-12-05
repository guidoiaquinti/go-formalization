package main

import (
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func word(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	return strconv.FormatUint(math.Float64bits(f), 10)
}

func main() {
	negativeZero := math.Copysign(0, -1)
	infinity := math.Inf(1)
	nan := math.NaN()
	cases := []struct {
		real, imaginary, radius, angle float64
	}{
		{0, negativeZero, 0, negativeZero},
		{negativeZero, 0, 0, math.Pi},
		{-2, negativeZero, 2, -math.Pi},
		{0, -2, 2, -math.Pi / 2},
		{infinity, -infinity, infinity, -math.Pi / 4},
		{-infinity, infinity, infinity, 3 * math.Pi / 4},
		{infinity, nan, infinity, nan},
		{nan, 1, nan, nan},
		{1, 1, math.Sqrt2, math.Pi / 4},
	}
	var input strings.Builder
	var expected []string
	swapped, realOnly, reversedAxes := 0, 0, 0
	for i, example := range cases {
		z := complex(example.real, example.imaginary)
		r, angle := cmplx.Polar(z)
		radiusWord, angleWord := word(example.radius), word(example.angle)
		if word(r) != radiusWord || word(angle) != angleWord {
			log.Fatalf("Polar row %d: got (%s, %s), want (%s, %s)", i, word(r), word(angle), radiusWord, angleWord)
		}
		if abs, phase := word(cmplx.Abs(z)), word(cmplx.Phase(z)); abs != radiusWord || phase != angleWord {
			log.Fatalf("Abs/Phase row %d: got (%s, %s), want (%s, %s)", i, abs, phase, radiusWord, angleWord)
		}
		if word(math.Abs(example.real)) != radiusWord {
			realOnly++
		}
		if word(cmplx.Phase(complex(example.imaginary, example.real))) != angleWord {
			reversedAxes++
		}
		if radiusWord != angleWord {
			swapped++
		}
		for profile := range 2 {
			fmt.Fprintln(&input, profile, profile, math.Float64bits(example.real), math.Float64bits(example.imaginary))
			expected = append(expected, radiusWord+" "+angleWord)
		}
	}
	if swapped != 8 || realOnly != 2 || reversedAxes != 6 {
		log.Fatalf("mutation mismatches: swapped polar outputs=%d, real-only abs=%d, reversed phase axes=%d",
			swapped, realOnly, reversedAxes)
	}
	for i, got := range check.LeanRows("godiff-cmplx-abs-phase", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("Lean row %d: got %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Abs, Phase and Polar passed %d native and %d Lean reviewer rows\n", len(cases), len(expected))
}
