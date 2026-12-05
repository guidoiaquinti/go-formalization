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
	type testCase struct{ x, want complex128 }
	cases := []testCase{
		{complex(0.5, nz), complex(math.Asinh(0.5), nz)},
		{complex(-1, 0), complex(math.Asinh(-1), 0)},
		{complex(nz, 1), complex(nz, math.Pi/2)},
		{complex(0, -0.5), complex(0, math.Asin(-0.5))},
		{complex(-inf, -inf), complex(-inf, -math.Pi/4)},
		{complex(inf, inf), complex(inf, math.Pi/4)},
		{complex(-inf, nan), complex(-inf, nan)},
		{complex(inf, -0.5), complex(inf, nz)},
		{complex(-inf, 0.5), complex(-inf, 0)},
		{complex(nan, nz), complex(nan, nz)},
		{complex(nan, -inf), complex(-inf, nan)},
		{complex(nan, 0.5), complex(nan, nan)},
		{complex(-0.5, inf), complex(-inf, math.Pi/2)},
		{complex(nz, -inf), complex(-inf, -math.Pi/2)},
	}
	for _, z := range []complex128{0.25 + 0.5i, -0.5 + 0.25i, 1 + 1i, 2 - 0.5i} {
		square := z * z
		offset := complex(1+real(square), imag(square))
		cases = append(cases, testCase{z, cmplx.Log(z + cmplx.Sqrt(offset))})
	}
	render := func(z complex128) string { return word(real(z)) + " " + word(imag(z)) }
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		wants[i] = render(c.want)
		if got := render(cmplx.Asinh(c.x)); got != wants[i] {
			log.Fatalf("Go Asinh case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, bit(arm), bit(fused),
			math.Float64bits(real(c.x)), math.Float64bits(imag(c.x)))
	}
	for i, got := range check.LeanRows("godiff-cmplx-asinh-acosh", len(cases), strings.NewReader(input.String())) {
		result, _, ok := strings.Cut(got, " | ")
		if !ok || result != wants[i] {
			log.Fatalf("Lean Asinh case %d got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Asinh controls agreed\n", len(cases))
}
