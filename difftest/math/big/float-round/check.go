package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	Form, Negative, Precision, Mode, Accuracy, Words, Sticky int
	Exponent, NewExponent                                    int64
	Mantissa, Want                                           string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func oracle(c input, setExponent bool) string {
	wire := func(form int, exp int64, acc, words int, mantissa string) string {
		return fmt.Sprintf("%d:%d:%d:%d:%s", form, exp, acc, words, mantissa)
	}
	direction := 1 - 2*c.Negative
	if setExponent {
		if c.NewExponent < big.MinExp {
			return wire(0, c.Exponent, -direction, c.Words, c.Mantissa)
		}
		if c.NewExponent > big.MaxExp {
			return wire(2, c.Exponent, direction, c.Words, c.Mantissa)
		}
		c.Form, c.Exponent = 1, c.NewExponent
	}
	const width = strconv.IntSize
	if c.Form != 1 || c.Words*width <= c.Precision {
		return wire(c.Form, c.Exponent, 0, c.Words, c.Mantissa)
	}
	m, ok := new(big.Int).SetString(c.Mantissa, 10)
	if !ok {
		log.Fatal(c.Mantissa)
	}
	// Place a known nonzero sticky contribution strictly below the
	// stored low bit. Its magnitude cannot change a non-tie decision.
	numerator := new(big.Int).Lsh(new(big.Int).Set(m), 1)
	numerator.Add(numerator, big.NewInt(int64(c.Sticky)))
	denominator := new(big.Int).Lsh(big.NewInt(1), uint(c.Words*width-c.Precision+1))
	exact := new(big.Rat).SetFrac(numerator, denominator)
	low := new(big.Int).Quo(exact.Num(), exact.Denom())
	lo := new(big.Rat).SetInt(low)
	hi := new(big.Rat).Add(lo, big.NewRat(1, 1))
	acc := 0
	if exact.Cmp(lo) != 0 {
		closer := new(big.Rat).Sub(exact, lo).Cmp(new(big.Rat).Sub(hi, exact))
		increase := []bool{closer > 0 || closer == 0 && low.Bit(0) == 1,
			closer >= 0, false, true, c.Negative == 1, c.Negative == 0}
		acc = -direction
		if increase[c.Mode] {
			low.Add(low, big.NewInt(1))
			acc = direction
		}
	}
	n := (c.Precision + width - 1) / width
	pad := uint(n*width - c.Precision)
	if low.BitLen() > c.Precision {
		if c.Exponent == big.MaxExp {
			m.Rsh(m, uint((c.Words-n)*width))
			m.Mod(m, new(big.Int).Lsh(big.NewInt(1), pad))
			return wire(2, c.Exponent, acc, n, m.String())
		}
		low.Rsh(low, 1)
		c.Exponent++
	}
	return wire(1, c.Exponent, acc, n, low.Lsh(low, pad).String())
}

func main() {
	f, err := os.CreateTemp("", "golean-float-round-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, strconv.IntSize, c.Form, c.Negative, c.Precision, c.Mode,
				c.Exponent, c.Accuracy, c.Mantissa, c.Words, c.Sticky, c.NewExponent)
		}
		for i, got := range check.LeanRows("godiff-math-big-float-round", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c, false) + "|" + oracle(c, true)
			if got != c.Want {
				log.Fatalf("%s %+v: Lean %q", label, c, got)
			}
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d Float.round and Float.setExpAndRound cases\n", label, len(rows))
	}
	const width = strconv.IntSize
	var fixed []input
	for _, words := range []int{1, 2, 3} {
		one := new(big.Int).Lsh(big.NewInt(1), uint(words*width-1))
		all := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(words*width)), big.NewInt(1))
		for _, m := range []*big.Int{one, new(big.Int).Add(one, big.NewInt(1)), all} {
			for _, precision := range []int{1, 2, width - 1, width, width + 1, words * width} {
				for mode := range 6 {
					for stencil := range 6 {
						exp := []int64{big.MinExp - 1, big.MinExp, big.MinExp + 1, big.MaxExp - 1, big.MaxExp, big.MaxExp + 1}[stencil]
						fixed = append(fixed, input{stencil % 3, stencil % 2, precision, mode,
							stencil%3 - 1, words, (stencil / 2) % 2,
							big.MaxExp, exp, m.String(), ""})
					}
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
				words := 1 + r.Intn(4)
				m := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(words*width)))
				m.SetBit(m, words*width-1, 1)
				rows[i] = input{r.Intn(3), r.Intn(2), 1 + r.Intn(words*width+8), r.Intn(6),
					r.Intn(3) - 1, words, r.Intn(2), int64(r.Int31()) - 1024, int64(r.Int31()) - 1024, m.String(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_ROUND", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatRound", "difftest/math/big/float-round/testdata/round_test.go"))
}
