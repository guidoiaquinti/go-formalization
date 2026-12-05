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
		{complex(0.5, nz), complex(math.Asin(0.5), nz)},
		{complex(-1, 0), complex(-math.Pi/2, 0)},
		{complex(nz, 1), complex(nz, math.Asinh(1))},
		{complex(0, -0.5), complex(0, math.Asinh(-0.5))},
		{complex(nz, nan), complex(nz, nan)},
		{complex(-inf, nan), complex(nan, -inf)},
		{complex(0.5, nan), complex(nan, nan)},
		{complex(nan, -inf), complex(nan, -inf)},
		{complex(-inf, inf), complex(-math.Pi/4, inf)},
		{complex(inf, -inf), complex(math.Pi/4, -inf)},
		{complex(-0.5, -inf), complex(nz, -inf)},
		{complex(0.5, inf), complex(0, inf)},
		{complex(inf, nz), complex(math.Pi/2, -inf)},
		{complex(-inf, 0.5), complex(-math.Pi/2, inf)},
		{complex(nan, 0.5), complex(nan, nan)},
	}
	for _, z := range []complex128{0.25 + 0.5i, -0.5 + 0.25i, 1 + 1i, 2 - 0.5i} {
		square := z * z
		offset := complex(1-real(square), -imag(square))
		rotated := complex(-imag(z), real(z))
		log := cmplx.Log(rotated + cmplx.Sqrt(offset))
		want := complex(imag(log), -real(log))
		cases = append(cases, testCase{z, want})
	}
	render := func(z complex128) string { return word(real(z)) + " " + word(imag(z)) }
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		wants[i] = render(c.want)
		if got := render(cmplx.Asin(c.x)); got != wants[i] {
			log.Fatalf("Go Asin case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, bit(arm), bit(fused),
			math.Float64bits(real(c.x)), math.Float64bits(imag(c.x)))
	}
	for i, got := range check.LeanRows("godiff-cmplx-asin-acos", len(cases), strings.NewReader(input.String())) {
		result, _, ok := strings.Cut(got, " | ")
		if !ok || result != wants[i] {
			log.Fatalf("Lean Asin case %d got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Asin controls agreed\n", len(cases))
}
