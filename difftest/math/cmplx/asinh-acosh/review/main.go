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
	arm, _, fused, err := cmplxprofile.Native()
	if err != nil {
		log.Fatal(err)
	}
	nz := math.Copysign(0, -1)
	inf := math.Inf(1)
	nan := math.NaN()
	halfPi := float64(math.Pi / 2)
	type testCase struct{ x, want complex128 }
	cases := []testCase{
		{0, complex(0, halfPi)},
		{complex(nz, 0), complex(0, halfPi)},
		{complex(0, nz), complex(0, -halfPi)},
		{complex(nz, nz), complex(0, -halfPi)},
		{1, 0},
		{complex(1, nz), complex(nz, 0)},
		{0.5, complex(0, halfPi-math.Asin(0.5))},
		{complex(-0.5, nz), complex(nz, halfPi-math.Asin(-0.5))},
		{complex(0, 0.5), complex(math.Asinh(0.5), halfPi)},
		{complex(0, -0.5), complex(math.Asinh(0.5), -halfPi)},
		{complex(0, inf), complex(inf, halfPi)},
		{complex(0, -inf), complex(inf, -halfPi)},
		{complex(inf, nz), complex(inf, nz)},
		{complex(0, nan), complex(nan, -halfPi)},
	}
	for _, z := range []complex128{complex(0.25, 0.5), complex(-0.25, -0.5)} {
		w := cmplx.Asin(z)
		want := complex(math.Abs(imag(w)), math.Copysign(halfPi-real(w), imag(z)))
		cases = append(cases, testCase{z, want})
	}
	render := func(z complex128) string { return word(real(z)) + " " + word(imag(z)) }
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		wants[i] = render(c.want)
		if got := render(cmplx.Acosh(c.x)); got != wants[i] {
			log.Fatalf("Go Acosh case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, bit(arm), bit(fused),
			math.Float64bits(real(c.x)), math.Float64bits(imag(c.x)))
	}
	for i, got := range check.LeanRows("godiff-cmplx-asinh-acosh", len(cases), strings.NewReader(input.String())) {
		_, result, ok := strings.Cut(got, " | ")
		if !ok || result != wants[i] {
			log.Fatalf("Lean Acosh case %d got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Acosh controls agreed\n", len(cases))
}
