package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	A, B       string
	ANeg, BNeg int
	Want       string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func mul(a, b *big.Int) *big.Int {
	result := new(big.Int)
	for i := 0; i < b.BitLen(); i++ {
		if b.Bit(i) == 1 {
			result.Add(result, new(big.Int).Lsh(a, uint(i)))
		}
	}
	return result
}

func oracle(c input) string {
	a, _ := new(big.Int).SetString(c.A, 10)
	b, _ := new(big.Int).SetString(c.B, 10)
	aNorm, bNorm, aSign, bSign := c.A, c.B, c.ANeg, c.BNeg
	if a.Sign() == 0 {
		bNorm, aSign = "1", 0
	} else if b.Sign() == 0 {
		bNorm = "1"
	} else {
		u, v := new(big.Int).Set(a), new(big.Int).Set(b)
		for v.Sign() != 0 {
			u, v = v, new(big.Int).Mod(u, v)
		}
		aNorm = new(big.Int).Quo(a, u).String()
		bNorm, bSign = new(big.Int).Quo(b, u).String(), 0
	}
	scaled, product := new(big.Int).Set(a), new(big.Int).Set(a)
	if b.Sign() != 0 {
		scaled = mul(a, b)
		product.Set(scaled)
	}
	if a.Sign() == 0 {
		product.Set(b)
		if b.Sign() == 0 {
			product.SetInt64(1)
		}
	}
	return fmt.Sprintf("%s:%d:%s:%d|%s|%s:%d", aNorm, aSign, bNorm, bSign, product, scaled, c.ANeg)
}

func main() {
	f, err := os.CreateTemp("", "golean-rat-internals-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, c.A, c.ANeg, c.B, c.BNeg)
		}
		for i, got := range check.LeanRows("godiff-math-big-rat-internals", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c)
			if got != c.Want {
				log.Fatalf("%s %+v got %q", label, c, got)
			}
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d rational-internal states\n", label, len(rows))
	}
	var fixed []input
	for a := 0; a <= 31; a++ {
		for b := 0; b <= 31; b++ {
			for s := range 4 {
				fixed = append(fixed, input{fmt.Sprint(a), fmt.Sprint(b), s % 2, s / 2, ""})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				draw := func() *big.Int {
					bound := new(big.Int).Lsh(big.NewInt(1), uint(r.Intn(257)))
					return new(big.Int).Rand(r, bound)
				}
				a, b, factor := draw(), draw(), draw()
				if i%3 == 0 {
					a.Mul(a, factor)
					b.Mul(b, factor)
				}
				rows[i] = input{a.String(), b.String(), r.Intn(2), r.Intn(2), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RAT_INTERNALS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanRatInternals", "difftest/math/big/rat-internals/testdata/rat_test.go"))
}
