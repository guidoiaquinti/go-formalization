package main

import (
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	cases := []struct {
		name     string
		got      complex128
		want     float64
		nan, inf bool
	}{
		{"NaN", cmplx.NaN(), math.NaN(), true, false},
		{"Inf", cmplx.Inf(), math.Inf(1), false, true},
	}
	var expected []string
	for _, c := range cases {
		word := math.Float64bits(c.want)
		if re, im := math.Float64bits(real(c.got)), math.Float64bits(imag(c.got)); re != word || im != word {
			log.Fatalf("%s components = (%#x, %#x), want (%#x, %#x)", c.name, re, im, word, word)
		}
		if nan, inf := cmplx.IsNaN(c.got), cmplx.IsInf(c.got); nan != c.nan || inf != c.inf {
			log.Fatalf("%s classification = NaN %t, Inf %t", c.name, nan, inf)
		}
		expected = append(expected, fmt.Sprintf("%d %d %t %t", word, word, c.nan, c.inf))
	}
	for i, got := range check.LeanRows("godiff-cmplx-sign-and-nan", len(cases), strings.NewReader("0\n1\n")) {
		if got != expected[i] {
			log.Fatalf("%s Lean result = %q, want %q", cases[i].name, got, expected[i])
		}
	}
	fmt.Println("Go and Lean passed both complex constructor controls")
}
