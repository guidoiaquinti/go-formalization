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
	cases := []struct{ x, y, sr, si, cr, ci float64 }{
		{inf, 0, nan, 0, nan, nz},
		{-inf, 0, nan, 0, nan, 0},
		{inf, nz, nan, nz, nan, 0},
		{nan, nz, nan, nz, nan, nz},
		{0, inf, 0, inf, inf, nz},
		{nz, inf, nz, inf, inf, 0},
		{0, -inf, 0, -inf, inf, 0},
		{nz, -inf, nz, -inf, inf, nz},
		{inf, -inf, nan, -inf, inf, nan},
		{nan, inf, nan, inf, inf, nan},
		{nz, nan, nz, nan, nan, 0},
		{0, nan, 0, nan, nan, 0},
		{1, nan, nan, nan, nan, nan},
		{inf, tiny, nan, nan, nan, nan},
		{tiny, -tiny, tiny, -tiny, 1, tiny * tiny},
		{-tiny, -tiny, -tiny, -tiny, 1, -tiny * tiny},
		{tiny, -inf, inf, -inf, inf, inf},
		{-tiny, inf, -inf, inf, inf, inf},
		{nz, nz, nz, nz, 1, nz},
	}
	render := func(z complex128) string { return word(real(z)) + " " + word(imag(z)) }
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		z := complex(c.x, c.y)
		wants[i] = render(complex(c.sr, c.si)) + " | " + render(complex(c.cr, c.ci))
		if got := render(cmplx.Sin(z)) + " | " + render(cmplx.Cos(z)); got != wants[i] {
			log.Fatalf("Go Sin/Cos case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, bit(arm), bit(expFused), bit(trigFused),
			math.Float64bits(c.x), math.Float64bits(c.y))
	}
	for i, got := range check.LeanRows("godiff-cmplx-rect-exp", len(cases), strings.NewReader(input.String())) {
		fields := strings.Split(got, " | ")
		if len(fields) != 4 || strings.Join(fields[2:], " | ") != wants[i] {
			log.Fatalf("Lean Sin/Cos case %d got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Sin and Cos branch/product controls agreed\n", len(cases))
}
