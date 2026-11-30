package main

import (
	"bytes"
	"fmt"
	"log"
	"math/big"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fraction struct{ n, d int64 }

type fixture struct {
	x, y       fraction
	same, mode int
	want       string
}

func main() {
	cases := []fixture{
		{fraction{0, 0}, fraction{1, 3}, 0, 0, "0/1:true|0/1:true|0/1:true|panic:-7/9:true|-1|1/3:true|-1/3:true|0/1:true|ok:0/1:true"},
		{fraction{-3, 2}, fraction{0, 0}, 0, 2, "-3/2:true|3/2:true|3/2:true|ok:-2/3:true|-1|-3/2:true|-3/2:true|0/1:true|panic:0/1:false"},
		{fraction{1, 6}, fraction{1, 3}, 0, 1, "1/6:true|1/6:true|-1/6:true|ok:6/1:true|-1|1/2:true|-1/6:true|1/18:true|ok:1/2:true"},
		{fraction{-3, 2}, fraction{7, 4}, 1, 1, "-3/2:true|3/2:true|3/2:true|ok:-2/3:true|0|-3/1:true|0/1:true|9/4:true|ok:1/1:true"},
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.x.n, c.x.d, c.y.n, c.y.d, c.same, c.mode)
	}
	var rejected [9]int
	for i, got := range check.LeanRows("godiff-big-rat-arithmetic", len(cases), &input) {
		c := cases[i]
		if actual := native(c); got != c.want || actual != c.want {
			log.Fatalf("row %d: Go %q Lean %q want %q", i, actual, got, c.want)
		}
		fields := strings.Split(got, "|")
		wrong := [9]string{fields[0], fields[0], fields[0], fields[3], fields[4], fields[5], fields[6], fields[7], fields[8]}
		if i == 0 {
			wrong[0] = "0/1:false"
			wrong[3] = "panic:0/1:true"
		}
		if i == 2 {
			wrong[4] = "0"
			wrong[5] = "9/18:true"
			wrong[6] = "1/6:true"
		}
		if i == 3 {
			wrong[7] = "-9/4:true"
		}
		if i == 1 {
			wrong[8] = "panic:0/1:true"
		}
		for j, w := range wrong {
			if w != fields[j] {
				rejected[j]++
			}
		}
	}
	if want := [9]int{1, 2, 3, 1, 1, 1, 1, 1, 1}; rejected != want {
		log.Fatalf("mutation counts %v want %v", rejected, want)
	}
	fmt.Printf("Rat arithmetic: %d pinned Go and Lean fixtures, mutation counts %v\n", len(cases), rejected)
}

func newRat(x fraction) *big.Rat {
	if x.d == 0 {
		return new(big.Rat)
	}
	return big.NewRat(x.n, x.d)
}

func view(x *big.Rat) string {
	a, b := x.Denom(), x.Denom()
	return fmt.Sprintf("%s/%s:%t", x.Num(), a, a == b)
}

func native(c fixture) string {
	makeArgs := func() (*big.Rat, *big.Rat) {
		a := newRat(c.x)
		if c.same == 1 {
			return a, a
		}
		return a, newRat(c.y)
	}
	run := func(call func(z, x, y *big.Rat) *big.Rat, status bool) (result string) {
		x, y := makeArgs()
		z := []*big.Rat{big.NewRat(-7, 9), x, y}[c.mode]
		beforeX, beforeY, prior := view(x), view(y), view(z)
		defer func() {
			if p := recover(); p != nil {
				if !status || p != "division by zero" || view(z) != prior {
					log.Fatalf("unexpected panic or receiver state change: %v", p)
				}
				result = "panic:" + view(z)
			}
			if x != z && view(x) != beforeX || y != z && view(y) != beforeY {
				log.Fatal("distinct operand changed")
			}
		}()
		if call(z, x, y) != z {
			log.Fatal("wrong result identity")
		}
		if status {
			return "ok:" + view(z)
		}
		return view(z)
	}
	x, y := makeArgs()
	unary := func(f func(*big.Rat, *big.Rat) *big.Rat) func(*big.Rat, *big.Rat, *big.Rat) *big.Rat {
		return func(z, x, _ *big.Rat) *big.Rat { return f(z, x) }
	}
	return strings.Join([]string{run(unary((*big.Rat).Set), false), run(unary((*big.Rat).Abs), false),
		run(unary((*big.Rat).Neg), false), run(unary((*big.Rat).Inv), true), fmt.Sprint(x.Cmp(y)),
		run((*big.Rat).Add, false), run((*big.Rat).Sub, false), run((*big.Rat).Mul, false), run((*big.Rat).Quo, true)}, "|")
}
