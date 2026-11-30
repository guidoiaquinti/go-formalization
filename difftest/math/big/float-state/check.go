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
	Kind, Exp, Precision, Mode, Accuracy int
	Sig                                  uint64
	Negative                             bool
}

type fixture struct {
	X, Z        state
	Alias, Sign bool
	Mode        int
	Want        string
}

func magnitude(s state) *big.Rat {
	n := new(big.Int).SetUint64(s.Sig)
	d := big.NewInt(1)
	if s.Exp >= 0 {
		n.Lsh(n, uint(s.Exp))
	} else {
		d.Lsh(d, uint(-s.Exp))
	}
	return new(big.Rat).SetFrac(n, d)
}

func wire(s state, rounded *big.Rat) string {
	text := "0"
	switch s.Kind {
	case 1:
		if rounded == nil {
			rounded = magnitude(s)
		}
		text = rounded.String()
	case 2:
		text = "inf"
	}
	return fmt.Sprintf("%s:%t:%d:%d:%d", text, s.Negative, s.Precision, s.Mode, s.Accuracy)
}

func nearest(x *big.Rat, exponent int, negative bool, mode int) (*big.Rat, int) {
	step := magnitude(state{Sig: 1, Exp: exponent})
	scaled := new(big.Rat).Quo(x, step)
	floor := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	if scaled.IsInt() {
		return x, 0
	}
	low := new(big.Rat).Mul(new(big.Rat).SetInt(floor), step)
	high := new(big.Rat).Add(low, step)
	near := new(big.Rat).Sub(x, low).Cmp(new(big.Rat).Sub(high, x))
	chooseHigh := [...]bool{
		near > 0 || near == 0 && floor.Bit(0) != 0,
		near >= 0, false, true, negative, !negative,
	}[mode]
	accuracy := -1
	if chooseHigh != negative {
		accuracy = 1
	}
	if chooseHigh {
		return high, accuracy
	}
	return low, accuracy
}

func oracle(c fixture) string {
	x, z := c.X, c.Z
	if c.Alias {
		z = x
	}
	set := x
	set.Precision, set.Mode, set.Accuracy = z.Precision, z.Mode, 0
	if set.Precision == 0 {
		set.Precision = x.Precision
	}
	var rounded *big.Rat
	if x.Kind == 1 {
		lost := bits.Len64(x.Sig) - set.Precision
		if lost > 0 {
			rounded, set.Accuracy = nearest(magnitude(x), x.Exp+lost, x.Negative, z.Mode)
		}
	}
	abs, neg := set, set
	abs.Negative = false
	neg.Negative = !neg.Negative
	inf, mode := z, z
	inf.Kind, inf.Negative, inf.Accuracy = 2, c.Sign, 0
	mode.Mode, mode.Accuracy = c.Mode, 0
	return strings.Join([]string{wire(set, rounded), wire(x, nil), wire(abs, rounded), wire(neg, rounded),
		wire(inf, nil), wire(mode, nil)}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-big-float-state-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	flag := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			for _, s := range []state{c.X, c.Z} {
				fmt.Fprint(&input, s.Kind, " ", flag(s.Negative), " ", s.Sig, " ", s.Exp, " ",
					s.Precision, " ", s.Mode, " ", s.Accuracy, " ")
			}
			fmt.Fprintln(&input, flag(c.Alias), c.Mode, flag(c.Sign))
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-float-state", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Float state rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, kind := range []int{0, 1, 2} {
		for _, sig := range []uint64{1, 3, 5, 7, 15, 16, 17, 31, ^uint64(0)} {
			for _, sign := range []bool{false, true} {
				for _, alias := range []bool{false, true} {
					for _, prec := range []int{0, 1, 2, 4, 53, 64, 96} {
						for mode := range 6 {
							x := state{kind, -3, 65, 5, -1, sig, sign}
							z := state{0, 0, prec, mode, 1, 0, !sign}
							fixed = append(fixed, fixture{x, z, alias, sign, (mode + 1) % 6, ""})
						}
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		draw := func() state {
			s := state{Kind: r.Intn(3), Exp: r.Intn(400) - 200, Mode: r.Intn(6), Accuracy: r.Intn(3) - 1,
				Sig: r.Uint64() | 1, Negative: r.Intn(2) != 0}
			if s.Kind == 1 {
				s.Precision = bits.Len64(s.Sig) + r.Intn(37)
			} else {
				s.Precision = r.Intn(92)
			}
			return s
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				x, z := draw(), draw()
				if z.Kind != 1 {
					z.Precision = r.Intn(20)
				}
				if i%4 == 0 && z.Kind != 1 {
					z.Precision = 0
				}
				rows[i] = fixture{x, z, i%5 == 0, i%2 == 0, r.Intn(6), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_STATE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatState", "difftest/math/big/float-state/testdata/float_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
