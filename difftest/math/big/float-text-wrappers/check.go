package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	Kind, Negative, Scale, Precision int
	Magnitude                        *big.Int
	Prefix                           []byte
}

func float(c input) *big.Float {
	sign := 1.0
	if c.Negative != 0 {
		sign = -1
	}
	x := new(big.Float).SetPrec(uint(c.Precision))
	switch c.Kind {
	case 3:
		return nil
	case 2:
		return x.SetInf(c.Negative != 0)
	case 1:
		x.SetInt(c.Magnitude)
		if c.Negative != 0 {
			x.Neg(x)
		}
		return x.SetMantExp(x, c.Scale)
	default:
		return x.SetFloat64(math.Copysign(0, sign))
	}
}

func floatString(x *big.Float) (value string) {
	defer func() {
		if fault := recover(); fault != nil {
			if _, ok := fault.(runtime.Error); !ok || x != nil {
				panic(fault)
			}
			value = "panic"
		}
	}()
	return wire([]byte(x.String()))
}

func wire(value []byte) string {
	var parts []string
	for _, b := range value {
		parts = append(parts, strconv.Itoa(int(b)))
	}
	return strings.Join(parts, ",")
}

func compare(label string, rows []input) {
	var text strings.Builder
	for _, c := range rows {
		fmt.Fprint(&text, c.Kind, " ", c.Negative, " ", c.Magnitude, " ", c.Scale, " ", c.Precision)
		for _, b := range c.Prefix {
			fmt.Fprint(&text, " ", b)
		}
		fmt.Fprintln(&text)
	}
	for i, got := range check.LeanRows("godiff-math-big-float-text-wrappers", len(rows), strings.NewReader(text.String())) {
		c := rows[i]
		x := float(c)
		capacity := len(c.Prefix)
		if i%2 == 0 {
			capacity += 256
		}
		var initial []byte
		if c.Prefix != nil || capacity > 0 {
			initial = make([]byte, len(c.Prefix), capacity)
			copy(initial, c.Prefix)
		}
		before := []byte(nil)
		wantString, wantText := "panic", "<nil>"
		if x != nil {
			wantString = wire([]byte(x.Text('g', 10)))
			wantText = x.Text('g', -1)
			before = x.Append(nil, 'p', 0)
		}
		prepend, err := x.AppendText(initial)
		if err != nil {
			log.Fatal(err)
		}
		if len(initial) > 0 && capacity >= len(prepend) && &initial[0] != &prepend[0] {
			log.Fatalf("%s row %d did not reuse append storage", label, i)
		}
		marshal, err := x.MarshalText()
		if err != nil {
			log.Fatal(err)
		}
		str := floatString(x)
		wantPrefix := append(bytes.Clone(c.Prefix), wantText...)
		if !bytes.Equal(prepend, wantPrefix) || string(marshal) != wantText || str != wantString ||
			!bytes.Equal(initial, c.Prefix) || x != nil && !bytes.Equal(x.Append(nil, 'p', 0), before) ||
			got != wire(prepend)+"|"+wire(marshal)+"|"+str {
			log.Fatalf("%s row %d %+v Lean %q, Go %q/%q/%q", label, i, c, got, prepend, marshal, str)
		}
	}
	fmt.Printf("%s: %d floating text wrapper cases\n", label, len(rows))
}

func main() {
	var fixed []input
	for kind := range 4 {
		for _, m := range []int64{1, 3, 9, 15, 32, 64, 99, 9999999999, 10000000005, 123456789012345} {
			x := big.NewInt(m)
			for _, shift := range []int{-128, -25, -24, -17, -14, -13, -1, 0, 1, 13, 19, 20, 31, 128} {
				for neg := range 2 {
					fixed = append(fixed, input{kind, neg, shift, x.BitLen(), x, nil}, input{kind, neg, shift, x.BitLen() + 7, x, []byte{0, 255, 31}})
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
				p := r.Intn(96) + 1
				x := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(p)))
				x.SetBit(x, p-1, 1)
				kind := 1
				if i%11 == 0 {
					kind = r.Intn(4)
				}
				prefix := make([]byte, r.Intn(10))
				_, _ = r.Read(prefix)
				rows[i] = input{kind, r.Intn(2), r.Intn(513) - 256, p + r.Intn(16), x, prefix}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
