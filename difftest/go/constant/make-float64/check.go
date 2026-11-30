package main

import (
	"bytes"
	"fmt"
	"go/constant"
	"log"
	"math"
	"math/big"
	"math/rand"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	compare := func(label string, words []uint64) {
		var input bytes.Buffer
		for _, word := range words {
			fmt.Fprintln(&input, word)
		}
		for i, got := range check.LeanRows("godiff-go-constant-make-float64", len(words), &input) {
			word := words[i]
			value := math.Float64frombits(word)
			want := "unknown"
			if !math.IsNaN(value) && !math.IsInf(value, 0) {
				// Decompose through big.Float rather than the pinned constructor's SetFloat64 on big.Rat.
				reference, accuracy := new(big.Float).SetFloat64(value).Rat(nil)
				if accuracy != big.Exact {
					log.Fatalf("implicit rounding in reference at %016x", word)
				}
				want = reference.String()
			}
			native := constant.MakeFloat64(value)
			if v, ok := constant.Val(native).(*big.Rat); ok {
				if native.Kind() != constant.Float || v.String() != want {
					log.Fatalf("%s %016x: Go rational %s expected %s", label, word, v, want)
				}
			} else if native.Kind() != constant.Unknown || constant.Val(native) != nil || want != "unknown" {
				log.Fatalf("%s %016x: Go %v expected %s", label, word, native, want)
			}
			if got != want {
				log.Fatalf("%s %016x: Lean %s expected %s", label, word, got, want)
			}
		}
		fmt.Printf("%s: %d binary64 rows matched\n", label, len(words))
	}
	var fixed []uint64
	const mask = uint64(1<<52 - 1)
	for exponent := range 2048 {
		for _, fraction := range []uint64{0, 1, 2, 1 << 51, mask - 1, mask} {
			word := uint64(exponent)<<52 | fraction
			fixed = append(fixed, word, word|1<<63)
		}
	}
	for start := 0; start < len(fixed); start += 4096 {
		compare("fixed exponents", fixed[start:min(start+4096, len(fixed))])
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			words := make([]uint64, 5000)
			for i := range words {
				words[i] = rng.Uint64()
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), words)
		}
	}
}
