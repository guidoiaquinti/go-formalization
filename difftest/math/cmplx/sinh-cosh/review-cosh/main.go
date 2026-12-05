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
	nz := math.Copysign(0, -1)
	inf := math.Inf(1)
	nan := math.Copysign(math.NaN(), -1)
	const tiny = 0x1p-40
	cases := []struct{ x, y, re, im float64 }{
		{nz, inf, nan, nz},
		{0, -inf, nan, nz},
		{nz, -inf, nan, 0},
		{nz, nan, nan, 0},
		{inf, nz, inf, nz},
		{-inf, 0, inf, nz},
		{-inf, nz, inf, 0},
		{-inf, inf, inf, nan},
		{inf, nan, inf, nan},
		{nan, nz, nan, nz},
		{nan, tiny, nan, nan},
		{tiny, inf, nan, nan},
		{tiny, -2 * tiny, 1, -2 * tiny * tiny},
		{-2 * tiny, -tiny, 1, 2 * tiny * tiny},
		{-inf, tiny, inf, -inf},
		{inf, tiny, inf, inf},
	}
	render := func(z complex128) string { return word(real(z)) + " " + word(imag(z)) }
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		wants[i] = render(complex(c.re, c.im))
		if got := render(cmplx.Cosh(complex(c.x, c.y))); got != wants[i] {
			log.Fatalf("Go Cosh case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, bit(arm), bit(expFused), bit(trigFused),
			math.Float64bits(c.x), math.Float64bits(c.y))
	}
	for i, got := range check.LeanRows("godiff-cmplx-sinh-cosh", len(cases), strings.NewReader(input.String())) {
		fields := strings.Split(got, " | ")
		if len(fields) != 2 || fields[1] != wants[i] {
			log.Fatalf("Lean Cosh case %d got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Cosh branch/product controls agreed\n", len(cases))
}
