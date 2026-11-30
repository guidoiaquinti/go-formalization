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
	N, Precision, Mode, Prior int
	Want                      string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func round(x *big.Int, precision, mode int) (*big.Int, int) {
	drop := x.BitLen() - precision
	if drop <= 0 {
		return x, 0
	}
	q := new(big.Int).Rsh(new(big.Int).Set(x), uint(drop))
	floor := new(big.Int).Lsh(new(big.Int).Set(q), uint(drop))
	if floor.Cmp(x) == 0 {
		return x, 0
	}
	half := new(big.Int).Lsh(big.NewInt(1), uint(drop-1))
	midpoint := new(big.Int).Add(new(big.Int).Set(floor), half)
	cmp := x.Cmp(midpoint)
	up := []bool{cmp > 0 || cmp == 0 && q.Bit(0) != 0, cmp >= 0, false, true, false, true}[mode]
	if !up {
		return floor, -1
	}
	return floor.Add(floor, half.Lsh(half, 1)), 1
}

func oracle(c input) string {
	p := c.Precision
	if p == 0 {
		p = 64
	}
	exponent := min(c.N, 27)
	initial := new(big.Int).Exp(big.NewInt(5), big.NewInt(int64(exponent)), nil)
	z, acc := round(initial, p, c.Mode)
	factor := big.NewInt(5)
	for k := c.N - exponent; k > 0; k >>= 1 {
		if k&1 != 0 {
			z, acc = round(new(big.Int).Mul(z, factor), p, c.Mode)
		}
		factor, _ = round(new(big.Int).Mul(factor, factor), p+64, 0)
	}
	shift := z.BitLen() - p
	if shift < 0 {
		z.Lsh(z, uint(-shift))
	} else {
		z.Rsh(z, uint(shift))
	}
	return fmt.Sprintf("%sp%+d:%d:%d:%d", z, shift, p, c.Mode, acc)
}

func main() {
	f, err := os.CreateTemp("", "golean-float-pow5-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, c.N, c.Precision, c.Mode, c.Prior)
		}
		for i, got := range check.LeanRows("godiff-math-big-float-pow5", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c)
			if got != c.Want {
				log.Fatalf("%s %+v got %q", label, c, got)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Float.pow5 rows\n", label, len(rows))
	}
	var fixed []input
	for _, n := range []int{0, 1, 2, 25, 26, 27, 28, 29, 31, 32, 63, 64, 127, 128, 255, 256, 511, 512, 1024} {
		for _, precision := range []int{0, 1, 2, 24, 53, 63, 64, 65, 127, 128} {
			for mode := range 6 {
				for prior := range 4 {
					fixed = append(fixed, input{n, precision, mode, prior, ""})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				rows[i] = input{r.Intn(513), r.Intn(129), r.Intn(6), r.Intn(4), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_POW5", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatPow5", "difftest/math/big/float-pow5/testdata/power_test.go"))
}
