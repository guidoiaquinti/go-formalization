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
	N      int
	X, Y   string
	Scalar uint64
	Want   string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func oracle(c input) string {
	x, _ := new(big.Int).SetString(c.X, 10)
	y, _ := new(big.Int).SetString(c.Y, 10)
	scalar := new(big.Int).SetUint64(c.Scalar)
	modulus := new(big.Int).Lsh(big.NewInt(1), uint(c.N*strconv.IntSize))
	add := func(other *big.Int) string {
		q, r := new(big.Int), new(big.Int)
		q.DivMod(new(big.Int).Add(x, other), modulus, r)
		return fmt.Sprintf("%s:%s", r, q)
	}
	sub := func(other *big.Int) string {
		q, r := new(big.Int), new(big.Int)
		q.DivMod(new(big.Int).Sub(x, other), modulus, r)
		return fmt.Sprintf("%s:%s", r, q.Neg(q))
	}
	if c.N == 0 {
		return fmt.Sprintf("0:0|0:0|0:%d|0:%d", c.Scalar, c.Scalar)
	}
	return strings.Join([]string{add(y), sub(y), add(scalar), sub(scalar)}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-vector-arith-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, strconv.IntSize, c.N, c.X, c.Y, c.Scalar)
		}
		for i, got := range check.LeanRows("godiff-math-big-vector-arith", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c)
			if got != c.Want {
				log.Fatalf("%s %+v: Lean %q", label, c, got)
			}
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d vector arithmetic rows\n", label, len(rows))
	}
	maxWord := uint64(^uint(0))
	var fixed []input
	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 15, 16, 31, 32, 33, 64} {
		bound := new(big.Int).Lsh(big.NewInt(1), uint(n*strconv.IntSize))
		mask := new(big.Int).Sub(bound, big.NewInt(1))
		values := []*big.Int{new(big.Int), big.NewInt(1), big.NewInt(2), mask, new(big.Int).Rsh(mask, 1)}
		for _, a := range values {
			for _, b := range values {
				for _, scalar := range []uint64{0, 1, 2, maxWord / 2, maxWord} {
					fixed = append(fixed, input{n, new(big.Int).Mod(a, bound).String(), new(big.Int).Mod(b, bound).String(), scalar, ""})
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
				n := r.Intn(65)
				bound := new(big.Int).Lsh(big.NewInt(1), uint(n*strconv.IntSize))
				a, b := new(big.Int).Rand(r, bound), new(big.Int).Rand(r, bound)
				if i%17 == 0 {
					a.SetInt64(0)
				}
				if i%19 == 0 {
					b.Sub(bound, big.NewInt(1))
				}
				rows[i] = input{n, a.String(), b.String(), r.Uint64() & maxWord, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_VECTOR_ARITH", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanVectorArith", "difftest/math/big/vector-arith/testdata/vector_test.go"))
}
