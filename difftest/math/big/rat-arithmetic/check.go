package main

import (
	"bytes"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fraction struct{ n, d *big.Int }
type fixture struct {
	x, y    fraction
	same    bool
	profile int
}

func (x fraction) init() *big.Rat {
	z := new(big.Rat)
	if x.d.Sign() != 0 {
		z.SetFrac(x.n, x.d)
	}
	return z
}

func (x fraction) denom() *big.Int {
	if x.d.Sign() == 0 {
		return big.NewInt(1)
	}
	return x.d
}
func (x fraction) wire() string { return fmt.Sprintf("%s/%s:%t", x.n, x.denom(), x.d.Sign() != 0) }

func canonical(n, d *big.Int) fraction {
	g, divisor, rest := new(big.Int).Abs(n), new(big.Int).Abs(d), new(big.Int)
	for divisor.Sign() != 0 {
		rest.Rem(g, divisor)
		g, divisor, rest = divisor, rest, g
	}
	a, b := new(big.Int).Quo(n, g), new(big.Int).Quo(d, g)
	if b.Sign() < 0 {
		a.Neg(a)
		b.Neg(b)
	}
	return fraction{a, b}
}
func frac(n, d int64) fraction { return fraction{big.NewInt(n), big.NewInt(d)} }

func oracle(c fixture) string {
	x, y := c.x, c.y
	if c.same {
		y = x
	}
	old := frac(-7, 9)
	if c.profile == 1 {
		old = x
	} else if c.profile == 2 {
		old = y
	}
	a, b := new(big.Int).Mul(x.n, y.denom()), new(big.Int).Mul(y.n, x.denom())
	d := new(big.Int).Mul(x.denom(), y.denom())
	inverse := "panic:" + old.wire()
	if x.n.Sign() != 0 {
		inverse = "ok:" + canonical(x.denom(), x.n).wire()
	}
	quo := "panic:" + old.wire()
	if b.Sign() != 0 {
		quo = "ok:" + canonical(a, b).wire()
	}
	return strings.Join([]string{
		fraction{x.n, x.denom()}.wire(), fraction{new(big.Int).Abs(x.n), x.denom()}.wire(),
		fraction{new(big.Int).Neg(x.n), x.denom()}.wire(), inverse, fmt.Sprint(a.Cmp(b)),
		canonical(new(big.Int).Add(a, b), d).wire(), canonical(new(big.Int).Sub(a, b), d).wire(),
		canonical(new(big.Int).Mul(x.n, y.n), d).wire(), quo,
	}, "|")
}

func native(c fixture) string {
	wire := func(r *big.Rat) string {
		d1, d2 := r.Denom(), r.Denom()
		return fmt.Sprintf("%s/%s:%t", r.Num(), d1, d1 == d2)
	}
	operands := func() (*big.Rat, *big.Rat) {
		x, y := c.x.init(), c.y.init()
		if c.same {
			y = x
		}
		return x, y
	}
	run := func(op func(z, x, y *big.Rat) *big.Rat, status bool) (result string) {
		x, y := operands()
		z := []*big.Rat{big.NewRat(-7, 9), x, y}[c.profile]
		beforeX, beforeY := wire(x), wire(y)
		defer func() {
			if p := recover(); p != nil {
				if p != "division by zero" || !status {
					panic(p)
				}
				result = "panic:" + wire(z)
			}
			if x != z && wire(x) != beforeX || y != z && wire(y) != beforeY {
				log.Fatal("distinct input changed")
			}
		}()
		if op(z, x, y) != z {
			log.Fatal("successful operation did not return receiver")
		}
		prefix := ""
		if status {
			prefix = "ok:"
		}
		return prefix + wire(z)
	}
	x, y := operands()
	computed := x.Cmp(y)
	wantX, wantY := c.x.wire(), c.y.wire()
	if c.same {
		wantY = wantX
	}
	if wire(x) != wantX || wire(y) != wantY {
		log.Fatal("Cmp changed its operands")
	}
	return strings.Join([]string{
		run(func(z, x, _ *big.Rat) *big.Rat { return z.Set(x) }, false),
		run(func(z, x, _ *big.Rat) *big.Rat { return z.Abs(x) }, false),
		run(func(z, x, _ *big.Rat) *big.Rat { return z.Neg(x) }, false),
		run(func(z, x, _ *big.Rat) *big.Rat { return z.Inv(x) }, true), fmt.Sprint(computed),
		run((*big.Rat).Add, false), run((*big.Rat).Sub, false), run((*big.Rat).Mul, false), run((*big.Rat).Quo, true),
	}, "|")
}

func compare(label string, cases []fixture) {
	var input bytes.Buffer
	for _, c := range cases {
		same := 0
		if c.same {
			same = 1
		}
		fmt.Fprintln(&input, c.x.n, c.x.d, c.y.n, c.y.d, same, c.profile)
	}
	for i, lean := range check.LeanRows("godiff-big-rat-arithmetic", len(cases), &input) {
		c := cases[i]
		got, want := native(c), oracle(c)
		if got != want || got != lean {
			log.Fatalf("%s row %d: Go %q Lean %q expected %q", label, i, got, lean, want)
		}
	}
	fmt.Printf("%s: %d rational arithmetic observations agree\n", label, len(cases))
}

func main() {
	source, copied := big.NewRat(-7, 9), new(big.Rat)
	copied.Set(source)
	source.Num().SetInt64(11)
	source.Denom().SetInt64(13)
	if copied.Num().Int64() != -7 || copied.Denom().Int64() != 9 {
		log.Fatal("Set retained source component backing")
	}
	edges := []fraction{frac(0, 0), frac(0, 1), frac(1, 1), frac(-1, 1), frac(1, 2), frac(-3, 2),
		frac(1, 3), frac(1, 6), frac(9223372036854775807, 2), frac(-9223372036854775807, 4611686018427387904)}
	var fixed []fixture
	for _, x := range edges {
		for _, y := range edges {
			for mode := range 3 {
				fixed = append(fixed, fixture{x, y, false, mode}, fixture{x, y, true, mode})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				x, y := randomFraction(r), randomFraction(r)
				if i%7 == 0 {
					x = edges[r.Intn(len(edges))]
				}
				if i%9 == 0 {
					y = edges[r.Intn(len(edges))]
				}
				cases[i] = fixture{x, y, i%5 == 0, r.Intn(3)}
			}
			compare(fmt.Sprintf("seed %d block %d", seed, block), cases)
		}
	}
}

func randomFraction(r *rand.Rand) fraction {
	magnitude := func() *big.Int {
		raw := make([]byte, r.Intn(25))
		if _, err := r.Read(raw); err != nil {
			log.Fatal(err)
		}
		return new(big.Int).SetBytes(raw)
	}
	x, y := magnitude(), magnitude()
	if r.Intn(2) == 0 {
		x.Neg(x)
	}
	if y.Sign() == 0 {
		y.SetInt64(1)
	}
	return canonical(x, y)
}
