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
	tiny := math.SmallestNonzeroFloat64
	type testCase struct{ x, want complex128 }
	cases := []testCase{
		{complex(nz, nz), complex(0, nz)},
		{complex(0, 0), 0},
		{complex(9, nz), complex(3, nz)},
		{complex(-9, nz), complex(0, -3)},
		{complex(-9, 0), 3i},
		{complex(nan, nz), complex(nan, nz)},
		{complex(3, -inf), complex(inf, -inf)},
		{complex(nan, inf), complex(inf, inf)},
		{complex(nz, 8), 2 + 2i},
		{complex(nz, -8), 2 - 2i},
		{complex(0, tiny), 0},
		{complex(0, -tiny), complex(0, nz)},
		{complex(8, -tiny), complex(math.Sqrt(8), 0)},
		{complex(inf, -1), complex(inf, nz)},
		{complex(-inf, -1), complex(0, -inf)},
		{complex(-inf, nan), complex(nan, inf)},
	}
	for _, base := range []testCase{
		{3 + 4i, 2 + 1i},
		{-3 + 4i, 1 + 2i},
		{3 - 4i, 2 - 1i},
		{-3 - 4i, 1 - 2i},
		{5 + 12i, 3 + 2i},
		{-5 - 12i, 2 - 3i},
	} {
		for _, exponent := range []int{-500, 0, 500} {
			scale := func(z complex128, shift int) complex128 {
				return complex(math.Ldexp(real(z), shift), math.Ldexp(imag(z), shift))
			}
			cases = append(cases, testCase{scale(base.x, exponent), scale(base.want, exponent/2)})
		}
	}
	render := func(z complex128) string { return word(real(z)) + " " + word(imag(z)) }
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		wants[i] = render(c.want)
		if got := render(cmplx.Sqrt(c.x)); got != wants[i] {
			log.Fatalf("Go Sqrt case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, bit(arm), bit(fused),
			math.Float64bits(real(c.x)), math.Float64bits(imag(c.x)))
	}
	for i, got := range check.LeanRows("godiff-cmplx-sqrt", len(cases), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("Lean Sqrt case %d got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Sqrt controls agreed\n", len(cases))
}
