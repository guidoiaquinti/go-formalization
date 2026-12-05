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

func words(z complex128) string {
	word := func(x float64) string {
		if math.IsNaN(x) {
			return "NaN"
		}
		return strconv.FormatUint(math.Float64bits(x), 10)
	}
	return word(real(z)) + " " + word(imag(z))
}

func observe(base, exponent complex128) (out string) {
	defer func() {
		if p := recover(); p != nil {
			if p != "not reached" {
				panic(p)
			}
			out = "panic: not reached"
		}
	}()
	return words(cmplx.Pow(base, exponent))
}

func main() {
	arm, expFused, trigFused, err := cmplxprofile.Native()
	if err != nil {
		log.Fatal(err)
	}
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	nz := math.Copysign(0, -1)
	inf := math.Inf(1)
	nan := math.NaN()
	type testCase struct {
		base, exponent complex128
		want           string
	}
	cases := []testCase{
		{0, complex(nan, 1), "NaN NaN"},
		{complex(nz, nz), complex(0, nan), "NaN NaN"},
		{0, complex(nan, inf), "panic: not reached"},
		{complex(nz, 0), complex(nan, -inf), "panic: not reached"},
		{0, complex(nz, 1), words(1)},
		{complex(nz, nz), complex(nz, -inf), words(1)},
		{0, complex(-2, nz), words(complex(inf, 0))},
		{0, complex(-2, -1), words(complex(inf, inf))},
		{0, complex(-inf, nan), words(complex(inf, inf))},
		{0, complex(inf, nan), words(0)},
		{complex(nz, nz), complex(2, -1), words(0)},
		{complex(2, nz), complex(3, nz), words(complex(8, nz))},
		{4, -0.5, words(complex(0.5, nz))},
	}
	polar := func(radius, angle float64) string {
		s, c := math.Sincos(angle)
		return words(complex(radius*c, radius*s))
	}
	cases = append(cases,
		testCase{complex(-4, nz), 0.5, polar(2, -math.Pi/2)},
		testCase{2, 1i, polar(1, math.Ln2)},
		testCase{1i, -1i, polar(math.Exp(math.Pi/2), 0)},
		testCase{2i, 1 + 1i, polar(2*math.Exp(-math.Pi/2), math.Pi/2+math.Ln2)},
	)
	var input strings.Builder
	for i, c := range cases {
		if got := observe(c.base, c.exponent); got != c.want {
			log.Fatalf("Go Pow case %d got %q, want %q", i, got, c.want)
		}
		fmt.Fprintln(&input, bit(arm), bit(expFused), bit(trigFused),
			math.Float64bits(real(c.base)), math.Float64bits(imag(c.base)),
			math.Float64bits(real(c.exponent)), math.Float64bits(imag(c.exponent)))
	}
	for i, got := range check.LeanRows("godiff-cmplx-pow", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].want {
			log.Fatalf("Lean Pow case %d got %q, want %q", i, got, cases[i].want)
		}
	}
	fmt.Printf("%d independent Pow controls agreed\n", len(cases))
}
