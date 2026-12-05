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
	const (
		sign    = uint64(1) << 63
		posInf  = uint64(0x7ff0000000000000)
		negInf  = posInf | sign
		payload = uint64(0x7ff0000000000042)
		qnan    = uint64(0x7ff8000000000031)
	)
	witnesses := []struct {
		re, im, imagConj uint64
		nan, inf         bool
	}{
		{0, 0, sign, false, false},
		{sign, sign, 0, false, false},
		{0, payload | sign, payload, true, false},
		{negInf, payload, payload | sign, false, true},
		{qnan, posInf, negInf, false, true},
		{sign, negInf, posInf, false, true},
		{posInf, 0, sign, false, true},
		{0, qnan, qnan | sign, true, false},
		{qnan, 0, sign, true, false},
		{1, sign | 1, 1, false, false},
	}
	var input strings.Builder
	misses := [3]int{}
	for _, w := range witnesses {
		fmt.Fprintln(&input, w.re, w.im)
		z := complex(math.Float64frombits(w.re), math.Float64frombits(w.im))
		conj := cmplx.Conj(z)
		if a, b := math.Float64bits(real(conj)), math.Float64bits(imag(conj)); a != w.re || b != w.imagConj {
			log.Fatalf("Conj(%#x,%#x) produced %#x,%#x, want %#x,%#x", w.re, w.im, a, b, w.re, w.imagConj)
		}
		if nan, inf := cmplx.IsNaN(z), cmplx.IsInf(z); nan != w.nan || inf != w.inf {
			log.Fatalf("classifying (%#x,%#x): got NaN=%t Inf=%t, want NaN=%t Inf=%t", w.re, w.im, nan, inf, w.nan, w.inf)
		}
		if w.im != w.imagConj {
			misses[0]++
		}
		if math.IsInf(real(z), 0) != w.inf {
			misses[1]++
		}
		if (math.IsNaN(real(z)) || math.IsNaN(imag(z))) != w.nan {
			misses[2]++
		}
	}
	if misses != [3]int{10, 2, 2} {
		log.Fatalf("mutation mismatches = %v, want [10 2 2]", misses)
	}
	for i, got := range check.LeanRows("godiff-cmplx-sign-and-nan", len(witnesses), strings.NewReader(input.String())) {
		w := witnesses[i]
		want := fmt.Sprintf("%d %d %t %t", w.re, w.imagConj, w.nan, w.inf)
		if got != want {
			log.Fatalf("witness %d: Lean got %q, want %q", i, got, want)
		}
	}
	fmt.Println("Go and Lean passed ten complex encoding controls")
}
