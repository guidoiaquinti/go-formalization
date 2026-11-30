package main

import (
	"bufio"
	"bytes"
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

const (
	zero = iota
	finite
	infinity
)

type operand struct {
	Kind, Sign, Exp, Prec, Mode int
	Sig                         uint64
}

type fixture struct {
	X, Y                          operand
	Prec, Mode, Destination, Same int
	Want                          string
}

func number(o operand) *big.Rat {
	n := new(big.Int)
	if o.Kind == finite {
		n.SetUint64(o.Sig)
	}
	r := new(big.Rat).SetInt(n)
	if o.Exp >= 0 {
		r.Mul(r, power(o.Exp))
	} else {
		r.Quo(r, power(-o.Exp))
	}
	if o.Sign != 0 {
		r.Neg(r)
	}
	return r
}

func power(exponent int) *big.Rat {
	unit := new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(max(0, exponent))))
	if exponent < 0 {
		unit.SetInt(new(big.Int).Lsh(big.NewInt(1), uint(-exponent)))
		unit.Inv(unit)
	}
	return unit
}

func round(value *big.Rat, prec, mode int) (*big.Rat, int) {
	positive := new(big.Rat).Abs(value)
	e := positive.Num().BitLen() - positive.Denom().BitLen() + 1 - prec
	step := power(e)
	scaled := new(big.Rat).Quo(positive, step)
	if scaled.IsInt() {
		return value, 0
	}
	q := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	low := new(big.Rat).Mul(new(big.Rat).SetInt(q), step)
	high := new(big.Rat).Add(low, step)
	near := new(big.Rat).Sub(positive, low).Cmp(new(big.Rat).Sub(high, positive))
	negative := value.Sign() < 0
	up := [6]bool{near > 0 || near == 0 && q.Bit(0) == 1, near >= 0, false, true, negative, !negative}[mode]
	result := low
	if up {
		result = high
	}
	if negative {
		result.Neg(result)
	}
	return result, result.Cmp(value)
}

func oracle(c fixture) string {
	x, y := c.X, c.Y
	if c.Same == 1 {
		y = x
	}
	prec, mode := c.Prec, c.Mode
	switch c.Destination {
	case 1:
		prec, mode = x.Prec, x.Mode
	case 2:
		prec, mode = y.Prec, y.Mode
	}
	if prec == 0 {
		prec = max(x.Prec, y.Prec)
	}
	wire := func(failure, kind string, neg bool, acc int) string {
		return fmt.Sprintf("%s:%s:%t:%d:%d:%d", failure, kind, neg, prec, mode, acc)
	}
	var answers []string
	for op := range 3 {
		xneg, yneg := x.Sign != 0, y.Sign != 0
		a, b := number(x), number(y)
		switch {
		case op == 2 && (x.Kind == infinity && y.Kind == zero || x.Kind == zero && y.Kind == infinity):
			answers = append(answers, wire("multiplication of zero with infinity", "0", false, 0))
			continue
		case op != 2 && x.Kind == infinity && y.Kind == infinity && (xneg == yneg) == (op == 1):
			message := "addition of infinities with opposite signs"
			if op == 1 {
				message = "subtraction of infinities with equal signs"
			}
			answers = append(answers, wire(message, "0", false, 0))
			continue
		case x.Kind == infinity || y.Kind == infinity:
			negative := xneg
			if x.Kind != infinity {
				negative = yneg != (op == 1)
			}
			if op == 2 {
				negative = xneg != yneg
			}
			answers = append(answers, wire("", "inf", negative, 0))
			continue
		}
		r := new(big.Rat)
		switch op {
		case 0:
			r.Add(a, b)
		case 1:
			r.Sub(a, b)
		case 2:
			r.Mul(a, b)
		}
		if r.Sign() == 0 {
			negative := mode == 4
			if op == 2 {
				negative = xneg != yneg
			} else if x.Kind == zero && y.Kind == zero {
				negative = xneg && yneg != (op == 1)
			}
			answers = append(answers, wire("", "0", negative, 0))
			continue
		}
		postNegate := op == 1 && x.Kind == zero
		if postNegate {
			r.Neg(r)
		}
		rounded, acc := round(r, prec, mode)
		negative := (rounded.Sign() < 0) != postNegate
		answers = append(answers, wire("", rounded.Abs(rounded).String(), negative, acc))
	}
	return strings.Join(answers, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-float-arith-*.gob")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			for _, o := range []operand{c.X, c.Y} {
				fmt.Fprint(&input, o.Kind, " ", o.Sign, " ", o.Sig, " ", o.Exp, " ", o.Prec, " ", o.Mode, " ")
			}
			fmt.Fprintln(&input, c.Prec, c.Mode, c.Destination, c.Same)
			c.Want = oracle(*c)
			must(enc.Encode(*c))
		}
		for i, got := range check.LeanRows("godiff-math-big-float-arith", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Float arithmetic rows\n", label, len(rows))
	}
	var operands []operand
	for sign := range 2 {
		operands = append(operands, operand{Kind: zero, Sign: sign}, operand{Kind: infinity, Sign: sign, Prec: 53, Mode: 5})
		for i, sig := range []uint64{1, 3, 5, 7, 15, ^uint64(0)} {
			operands = append(operands, operand{finite, sign, i - 3, max(7, bits.Len64(sig)), i, sig})
		}
	}
	var fixed []fixture
	for _, x := range operands {
		for _, y := range operands {
			for mode := range 6 {
				for _, prec := range []int{0, 1, 2, 64, 96} {
					fixed = append(fixed, fixture{x, y, prec, mode, 0, 0, ""})
				}
			}
			fixed = append(fixed, fixture{x, y, 0, 0, 1, 0, ""}, fixture{x, y, 0, 0, 2, 0, ""})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		draw := func() operand {
			sig := r.Uint64() | 1
			kind := finite
			if r.Intn(4) == 0 {
				kind = 2 * r.Intn(2)
			}
			prec := r.Intn(32)
			if kind == finite {
				prec += bits.Len64(sig)
			}
			return operand{kind, r.Intn(2), r.Intn(401) - 200, prec, r.Intn(6), sig}
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				x, y := draw(), draw()
				alias := 0
				if i%8 == 0 {
					alias = 1
				} else if i%8 == 1 && x.Kind == finite {
					y = x
					y.Sign = 1 - x.Sign
				}
				rows[i] = fixture{x, y, r.Intn(132), r.Intn(6), r.Intn(3), alias, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_ARITH", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatArith", "difftest/math/big/float-arith/testdata/arith_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
