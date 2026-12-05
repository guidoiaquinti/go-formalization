package main

import (
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const sign = uint64(1) << 63
const infinity = uint64(0x7ff0000000000000)

func main() {
	var input strings.Builder
	const nanWord = uint64(0x7ff8000000000001)
	nan := cmplx.NaN()
	if re, im := math.Float64bits(real(nan)), math.Float64bits(imag(nan)); re != nanWord || im != nanWord || !cmplx.IsNaN(nan) || cmplx.IsInf(nan) {
		log.Fatalf("NaN constructor returned (%#x, %#x), want signed words (%#x, %#x) classed as NaN only", re, im, nanWord, nanWord)
	}
	inf := cmplx.Inf()
	if re, im := math.Float64bits(real(inf)), math.Float64bits(imag(inf)); re != infinity || im != infinity || !cmplx.IsInf(inf) || cmplx.IsNaN(inf) {
		log.Fatalf("Inf constructor returned (%#x, %#x), want signed words (%#x, %#x) classed as infinity only", re, im, infinity, infinity)
	}
	input.WriteString("0\n1\n")
	expected := []string{
		fmt.Sprintf("%d %d true false", nanWord, nanWord),
		fmt.Sprintf("%d %d false true", infinity, infinity),
	}
	appendCase := func(re, im uint64) {
		x := complex(math.Float64frombits(re), math.Float64frombits(im))
		wantImag := im + sign
		magRe, magIm := re&^sign, im&^sign
		wantInf := magRe == infinity || magIm == infinity
		wantNaN := !wantInf && (magRe > infinity || magIm > infinity)
		conj, nan, inf := cmplx.Conj(x), cmplx.IsNaN(x), cmplx.IsInf(x)
		if a, b := math.Float64bits(real(conj)), math.Float64bits(imag(conj)); a != re || b != wantImag || nan != wantNaN || inf != wantInf {
			log.Fatalf("input (%#x, %#x): Go returned (%#x, %#x, NaN=%t, Inf=%t), want (%#x, %#x, NaN=%t, Inf=%t)",
				re, im, a, b, nan, inf, re, wantImag, wantNaN, wantInf)
		}
		back := cmplx.Conj(conj)
		if math.Float64bits(real(back)) != re || math.Float64bits(imag(back)) != im {
			log.Fatalf("double conjugation changed (%#x, %#x)", re, im)
		}
		fmt.Fprintln(&input, re, im)
		expected = append(expected, fmt.Sprintf("%d %d %t %t", re, wantImag, wantNaN, wantInf))
	}
	magnitudes := []uint64{0, 1, (1 << 52) - 1, 1 << 52, 0x3ff0000000000000,
		infinity - 1, infinity, infinity + 1, infinity | (1 << 51), ^sign}
	for _, re := range magnitudes {
		for _, im := range magnitudes {
			for _, reSign := range []uint64{0, sign} {
				for _, imSign := range []uint64{0, sign} {
					appendCase(re|reSign, im|imSign)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			re, im := random.Uint64(), random.Uint64()
			switch i % 4 {
			case 1:
				re |= infinity
			case 2:
				im |= infinity
			case 3:
				re |= infinity
				im = im&sign | infinity
			}
			appendCase(re, im)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-sign-and-nan", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d component pairs and two constructor profiles matched in Go and Lean\n", len(expected)-2)
}
