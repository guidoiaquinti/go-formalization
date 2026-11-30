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
	X, Y, Want                    string
	N, M, ProductSize, SquareSize int
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func parse(s string) *big.Int {
	x, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Fatal(s)
	}
	return x
}

func multiply(x, y *big.Int) string {
	p := new(big.Int)
	for i := 0; i < y.BitLen(); i++ {
		if y.Bit(i) != 0 {
			p.Add(p, new(big.Int).Lsh(x, uint(i)))
		}
	}
	return p.String()
}

func oracle(c input) string {
	x, y := parse(c.X), parse(c.Y)
	p, s := "panic:bad karatsuba length", "panic:bad karatsubaSqr length"
	if c.N == c.M && c.ProductSize == 2*c.N {
		p = multiply(x, y)
	}
	if c.SquareSize == 2*c.N {
		s = multiply(x, x)
	}
	return p + "|" + s
}

func main() {
	f, err := os.CreateTemp("", "golean-karatsuba-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	const width = strconv.IntSize
	bound := func(n int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(n*width)) }
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, width, c.X, c.N, c.Y, c.M, c.ProductSize, c.SquareSize)
		}
		for i, got := range check.LeanRows("godiff-math-big-karatsuba", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c)
			if got != c.Want {
				log.Fatalf("%s %+v: Lean %q", label, c, got)
			}
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d Karatsuba rows\n", label, len(rows))
	}
	var fixed []input
	large := []int{0, 1, 2, 11, 12, 39, 40, 41, 78, 79, 80, 81, 82, 159, 160, 161}
	for _, n := range large {
		hi := bound((n + 1) / 2)
		all := new(big.Int).Sub(bound(n), big.NewInt(1))
		mixed := new(big.Int).Sub(new(big.Int).Set(hi), big.NewInt(1))
		if n > 1 {
			mixed.Add(mixed, hi)
		}
		for _, x := range []*big.Int{new(big.Int), all, mixed} {
			for _, y := range []*big.Int{new(big.Int), all, mixed} {
				a, b := new(big.Int).Mod(x, bound(n)).String(), new(big.Int).Mod(y, bound(n)).String()
				fixed = append(fixed, input{a, b, "", n, n, 2 * n, 2 * n}, input{a, b, "", n, n, 2*n + 1, 2*n + 1})
			}
		}
		fixed = append(fixed, input{"0", "0", "", n, n + 1, 2 * (n + 1), 2 * n})
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				n := 1 + r.Intn(8)
				if i%128 == 0 {
					n = 39 + r.Intn(44)
				}
				x := new(big.Int).Rand(r, bound(n))
				y := new(big.Int).Rand(r, bound(n))
				rows[i] = input{x.String(), y.String(), "", n, n, 2 * n, 2 * n}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_KARATSUBA", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanKaratsuba", "difftest/math/big/karatsuba/testdata/karatsuba_test.go"))
}
