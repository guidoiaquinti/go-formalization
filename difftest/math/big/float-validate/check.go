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
	Form, Precision, Words, Negative int
	Exponent                         int32
	Mantissa, Want                   string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func oracle(c input) string {
	const panicText = "|validate called but debugFloat is not set"
	switch {
	case c.Form != 1:
		return panicText
	case c.Words == 0:
		return "nonzero finite number with empty mantissa" + panicText
	}
	m, ok := new(big.Int).SetString(c.Mantissa, 10)
	if !ok {
		log.Fatal(c.Mantissa)
	}
	if m.BitLen() < c.Words*strconv.IntSize {
		top := new(big.Int).Rsh(m, uint((c.Words-1)*strconv.IntSize))
		text := fmt.Sprintf("0x.%sp%+d", strings.TrimRight(m.Text(16), "0"), c.Exponent)
		if c.Negative != 0 {
			text = "-" + text
		}
		return fmt.Sprintf("msb not set in last word %#x of %s", top, text) + panicText
	}
	if c.Precision == 0 {
		return "zero precision finite number" + panicText
	}
	return panicText
}

func main() {
	f, err := os.CreateTemp("", "golean-float-validate-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, strconv.IntSize, c.Form, c.Precision, c.Words,
				c.Mantissa, c.Negative, c.Exponent)
		}
		for i, got := range check.LeanRows("godiff-math-big-float-validate", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c)
			if c.Want != got {
				log.Fatalf("%s %+v: Lean %q", label, c, got)
			}
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d Float validation cases\n", label, len(rows))
	}
	const width = strconv.IntSize
	var fixed []input
	for n := 0; n <= 4; n++ {
		values := []*big.Int{big.NewInt(0)}
		if n != 0 {
			low := new(big.Int).Lsh(big.NewInt(1), uint((n-1)*width))
			msb := new(big.Int).Lsh(big.NewInt(1), uint(n*width-1))
			values = []*big.Int{low, new(big.Int).Sub(msb, big.NewInt(1)), msb}
		}
		for _, m := range values {
			for form := range 3 {
				for sign := range 2 {
					for _, p := range []int{0, 1, 63, 64, 65} {
						for _, exp := range []int32{big.MinExp, -1, 0, 1, big.MaxExp} {
							fixed = append(fixed, input{form, p, n, sign, exp, m.String(), ""})
						}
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
				n := r.Intn(5)
				m := new(big.Int)
				if n > 0 {
					m.Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(n*width)))
					m.SetBit(m, (n-1)*width, 1)
					if i%4 == 0 {
						m.Rsh(m, uint((n-1)*width))
						m.Lsh(m, uint((n-1)*width))
					}
				}
				p := r.Intn(257)
				if i%7 == 0 {
					p = 0
				}
				rows[i] = input{r.Intn(3), p, n, r.Intn(2), int32(r.Uint32()), m.String(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_VALIDATE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatValidate", "difftest/math/big/float-validate/testdata/validate_test.go"))
}
