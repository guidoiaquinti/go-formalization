package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	a, b     *big.Int
	x, y     int64
	unsigned uint64
	initial  int64
}

func main() {
	edges := []int64{math.MinInt64, math.MinInt64 + 1, -999, -9, -6, -1, 0, 1, 2, 7, 9, 999, math.MaxInt64}
	var fixed []fixture
	for _, x := range edges {
		for _, y := range edges {
			for _, shift := range []uint{0, 64, 128} {
				for _, initial := range []int64{-7, 7} {
					a := new(big.Int).Lsh(big.NewInt(x), shift)
					b := new(big.Int).Lsh(big.NewInt(y), shift)
					for _, u := range []uint64{0, 1, 1 << 63, math.MaxUint64} {
						fixed = append(fixed, fixture{a, b, x, y, u, initial})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				a, b := magnitude(r), magnitude(r)
				x, y := int64(r.Uint64()), int64(r.Uint64())
				if i%7 == 0 {
					b.SetInt64(0)
				}
				if i%11 == 0 {
					y = 0
				}
				old := int64(7)
				if i%2 == 0 {
					old = -7
				}
				cases[i] = fixture{a, b, x, y, r.Uint64(), old}
			}
			compare(fmt.Sprintf("seed %d block %d", seed, block), cases)
		}
	}
}

func magnitude(r *rand.Rand) *big.Int {
	raw := make([]byte, r.Intn(33))
	if _, err := r.Read(raw); err != nil {
		log.Fatal(err)
	}
	x := new(big.Int).SetBytes(raw)
	if r.Intn(2) == 0 {
		x.Neg(x)
	}
	return x
}

func compare(label string, cases []fixture) {
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.a, c.b, c.x, c.y, c.unsigned, c.initial)
	}
	for i, got := range check.LeanRows("godiff-big-rat-construct", len(cases), &input) {
		c := cases[i]
		want, actual := oracle(c), native(c)
		if got != want || actual != want {
			log.Fatalf("%s row %d: Lean %q Go %q want %q", label, i, got, actual, want)
		}
	}
	fmt.Printf("%s: %d exact rational construction rows agree\n", label, len(cases))
}

func reduced(a, b *big.Int) (*big.Int, *big.Int) {
	x, y := new(big.Int).Abs(a), new(big.Int).Abs(b)
	r, s := new(big.Int).Set(x), new(big.Int).Set(y)
	for s.Sign() != 0 {
		r, s = s, new(big.Int).Rem(r, s)
	}
	x.Quo(x, r)
	y.Quo(y, r)
	if a.Sign()*b.Sign() < 0 {
		x.Neg(x)
	}
	return x, y
}

func oracle(c fixture) string {
	var arbitrary string
	if c.b.Sign() == 0 {
		updated := 7
		if c.a.Sign() < 0 {
			updated = -7
		}
		arbitrary = fmt.Sprintf("panic:%d/9", updated)
	} else {
		n, d := reduced(c.a, c.b)
		arbitrary = fmt.Sprintf("ok:%s/%s", n, d)
	}
	constructed, word, sign, integral := "panic", fmt.Sprintf("panic:%d/9", c.initial), 0, true
	if c.y != 0 {
		n, d := reduced(big.NewInt(c.x), big.NewInt(c.y))
		constructed = n.String() + "/" + d.String()
		word = "ok:" + constructed
		sign, integral = n.Sign(), d.Int64() == 1 && d.IsInt64()
	}
	return fmt.Sprintf("%s|%s|%s|%s/1|%d/1|%d/1|%d|%t", arbitrary, word, constructed, c.a, c.x, c.unsigned, sign, integral)
}

func ratWire(x *big.Rat) string { return x.Num().String() + "/" + x.Denom().String() }

func recoverDivision(action func()) (panicked bool) {
	defer func() {
		if p := recover(); p != nil {
			if p != "division by zero" {
				panic(p)
			}
			panicked = true
		}
	}()
	action()
	return false
}

func native(c fixture) string {
	wireMutation := func(apply func(*big.Rat) *big.Rat) string {
		dst := big.NewRat(c.initial, 9)
		p := recoverDivision(func() {
			if apply(dst) != dst {
				log.Fatal("wrong successful receiver")
			}
		})
		if p {
			return "panic:" + ratWire(dst)
		}
		return "ok:" + ratWire(dst)
	}
	beforeA, beforeB := c.a.String(), c.b.String()
	frac := wireMutation(func(dst *big.Rat) *big.Rat { return dst.SetFrac(c.a, c.b) })
	frac64 := wireMutation(func(dst *big.Rat) *big.Rat { return dst.SetFrac64(c.x, c.y) })
	created := new(big.Rat)
	construct := "panic"
	if !recoverDivision(func() { created = big.NewRat(c.x, c.y) }) {
		construct = ratWire(created)
	}
	x := new(big.Int).Set(c.a)
	intDst := big.NewRat(c.initial, 9)
	if intDst.SetInt(x) != intDst {
		log.Fatal("SetInt did not return receiver")
	}
	x.SetInt64(1234)
	int64Dst, uint64Dst := big.NewRat(c.initial, 9), big.NewRat(c.initial, 9)
	if int64Dst.SetInt64(c.x) != int64Dst || uint64Dst.SetUint64(c.unsigned) != uint64Dst {
		log.Fatal("integer setter did not return receiver")
	}
	if c.a.String() != beforeA || c.b.String() != beforeB {
		log.Fatal("setter changed separate operand")
	}
	return strings.Join([]string{frac, frac64, construct, ratWire(intDst), ratWire(int64Dst), ratWire(uint64Dst),
		strconv.Itoa(created.Sign()), strconv.FormatBool(created.IsInt())}, "|")
}
