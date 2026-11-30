package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/bits"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type state struct {
	Kind, Offset, Precision, Mode int
	Significand                   uint64
	Negative                      bool
}

type fixture struct {
	X, Y                   state
	Precision, Mode, Alias int
	N, D                   string
	Want                   string
}

func power(e int) *big.Rat {
	n, d := big.NewInt(1), big.NewInt(1)
	if e >= 0 {
		n.Lsh(n, uint(e))
	} else {
		d.Lsh(d, uint(-e))
	}
	return new(big.Rat).SetFrac(n, d)
}

func magnitude(s state) *big.Rat {
	k := new(big.Rat).SetInt(new(big.Int).SetUint64(s.Significand))
	return k.Mul(k, power(s.Offset))
}

func rendered(value string, negative bool, p, mode, accuracy int) string {
	return fmt.Sprintf("%s:%t:%d:%d:%d", value, negative, p, mode, accuracy)
}

func exactRounded(r *big.Rat, negative bool, precision, mode int) string {
	if r.Sign() == 0 {
		return rendered("0", negative, precision, mode, 0)
	}
	exp := r.Num().BitLen() - r.Denom().BitLen()
	if r.Cmp(power(exp)) < 0 {
		exp--
	}
	step := power(exp + 1 - precision)
	scaled := new(big.Rat).Quo(r, step)
	if scaled.IsInt() {
		return rendered(r.String(), negative, precision, mode, 0)
	}
	k := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	low := new(big.Rat).Mul(new(big.Rat).SetInt(k), step)
	high := new(big.Rat).Add(low, step)
	sign := new(big.Rat).Sub(r, low).Cmp(new(big.Rat).Sub(high, r))
	up := [6]bool{sign > 0 || sign == 0 && k.Bit(0) != 0, sign >= 0, false, true, negative, !negative}[mode]
	acc := -1
	if up != negative {
		acc = 1
	}
	if up {
		low = high
	}
	return rendered(low.String(), negative, precision, mode, acc)
}

func oracle(c fixture) string {
	x, y := c.X, c.Y
	p, mode := c.Precision, c.Mode
	switch c.Alias {
	case 1:
		p, mode = x.Precision, x.Mode
	case 2:
		p, mode = y.Precision, y.Mode
	}
	if p == 0 {
		p = max(x.Precision, y.Precision)
	}
	negative := x.Negative != y.Negative
	var q string
	switch {
	case x.Kind == 1 && y.Kind == 1:
		q = exactRounded(new(big.Rat).Quo(magnitude(x), magnitude(y)), negative, p, mode)
	case x.Kind == y.Kind:
		q = "panic:division of zero by zero or infinity by infinity:" + rendered("0", false, p, mode, 0)
	case x.Kind == 0 || y.Kind == 2:
		q = rendered("0", negative, p, mode, 0)
	default:
		q = rendered("inf", negative, p, mode, 0)
	}
	n, ok := new(big.Int).SetString(c.N, 10)
	if !ok {
		log.Fatal(c.N)
	}
	d, ok := new(big.Int).SetString(c.D, 10)
	if !ok {
		log.Fatal(c.D)
	}
	r := new(big.Rat).SetFrac(n, d)
	prec := c.Precision
	if prec == 0 {
		prec = max(64, r.Num().BitLen(), r.Denom().BitLen())
	}
	negativeRat := r.Sign() < 0
	return q + "|" + exactRounded(r.Abs(r), negativeRat, prec, c.Mode)
}

func main() {
	f, err := os.CreateTemp("", "golean-float-quotient-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			for _, s := range []state{c.X, c.Y} {
				sign := 0
				if s.Negative {
					sign = 1
				}
				fmt.Fprint(&input, s.Kind, " ", sign, " ", s.Significand, " ", s.Offset, " ", s.Precision, " ", s.Mode, " ")
			}
			fmt.Fprintln(&input, c.Precision, c.Mode, c.Alias, c.N, c.D)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-float-quotient", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Float quotient rows\n", label, len(rows))
	}
	var fixed []fixture
	for x := range 3 {
		for y := range 3 {
			for mode := range 6 {
				for alias := range 3 {
					for _, p := range []int{0, 1, 2, 4, 53, 65} {
						for _, n := range []string{"0", "-7", "18446744073709551617"} {
							a, b := state{x, -2, 64, (mode + 1) % 6, 7, x%2 == 0}, state{y, 0, 65, (mode + 2) % 6, 3, y%2 != 0}
							fixed = append(fixed, fixture{a, b, p, mode, alias, n, []string{"1", "2", "3"}[(mode+alias)%3], ""})
						}
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		draw := func(i int) state {
			v := r.Uint64() | 1
			kind := 1
			if i%8 == 0 {
				kind = r.Intn(3)
			}
			return state{kind, r.Intn(300) - 150, bits.Len64(v) + r.Intn(24), r.Intn(6), v, r.Intn(2) == 0}
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := big.NewInt(int64(r.Uint64()))
				n.Lsh(n, uint(r.Intn(100)))
				d := big.NewInt(int64(r.Uint64()>>1) | 1)
				if i%3 == 0 {
					d.Lsh(d, uint(r.Intn(100)))
				}
				if i%7 == 0 {
					d.SetInt64(1)
				}
				p := 1 + r.Intn(100)
				if i%5 == 0 {
					p = 0
				}
				rows[i] = fixture{draw(i), draw(i + 3), p, r.Intn(6), r.Intn(3), n.String(), d.String(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_QUOTIENT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatQuotient", "difftest/math/big/float-quotient/testdata/quotient_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
