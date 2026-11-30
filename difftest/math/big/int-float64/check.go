package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	compare := func(label string, integers []*big.Int) {
		var input strings.Builder
		for _, n := range integers {
			fmt.Fprintln(&input, n)
		}
		for i, got := range check.LeanRows("godiff-math-big-int-float64", len(integers), strings.NewReader(input.String())) {
			n := integers[i]
			r := new(big.Rat).SetInt(n)
			f, _ := r.Float64()
			accuracy := 0
			switch {
			case math.IsInf(f, 1):
				accuracy = 1
			case math.IsInf(f, -1):
				accuracy = -1
			default:
				accuracy = new(big.Rat).SetFloat64(f).Cmp(r)
			}
			want := fmt.Sprintf("%d:%d", math.Float64bits(f), accuracy)
			actual, acc := n.Float64()
			if math.Float64bits(actual) != math.Float64bits(f) || int(acc) != accuracy || got != want {
				log.Fatalf("%s input %s: Go %d:%d Lean %q oracle %q", label, n, math.Float64bits(actual), acc, got, want)
			}
		}
		fmt.Printf("%s: %d integer-to-binary64 rows\n", label, len(integers))
	}
	fixed := []*big.Int{big.NewInt(0)}
	for _, exp := range []uint{1, 32, 52, 53, 54, 63, 64, 65, 969, 970, 971, 1023, 1024, 1100} {
		base := new(big.Int).Lsh(big.NewInt(1), exp)
		for _, delta := range []int64{-3, -2, -1, 0, 1, 2, 3} {
			n := new(big.Int).Add(base, big.NewInt(delta))
			fixed = append(fixed, n, new(big.Int).Neg(n))
		}
	}
	midpoint := new(big.Int).Lsh(big.NewInt(1), 1024)
	midpoint.Sub(midpoint, new(big.Int).Lsh(big.NewInt(1), 970))
	for _, delta := range []int64{-1, 0, 1} {
		n := new(big.Int).Add(midpoint, big.NewInt(delta))
		fixed = append(fixed, n, new(big.Int).Neg(n))
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]*big.Int, 5000)
			for i := range rows {
				n := big.NewInt(int64(r.Uint64()))
				if i%2 == 0 {
					n.Lsh(n, uint(r.Intn(1101)))
				}
				if i%3 == 0 {
					n.Add(n, big.NewInt(int64(r.Uint64())))
				}
				rows[i] = n
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
