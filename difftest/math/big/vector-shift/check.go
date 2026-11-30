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
	N, Shift int
	X, Want  string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func oracle(c input) string {
	x, ok := new(big.Int).SetString(c.X, 10)
	if !ok {
		log.Fatal(c.X)
	}
	width := strconv.IntSize
	modulus := new(big.Int).Lsh(big.NewInt(1), uint(c.N*width))
	left := new(big.Int).Lsh(x, uint(c.Shift))
	overflow, shiftedLeft := new(big.Int), new(big.Int)
	overflow.QuoRem(left, modulus, shiftedLeft)
	scale := new(big.Int).Lsh(big.NewInt(1), uint(c.Shift))
	shiftedRight, discarded := new(big.Int), new(big.Int)
	shiftedRight.QuoRem(x, scale, discarded)
	discarded.Lsh(discarded, uint(width-c.Shift))
	return fmt.Sprintf("%s:%s|%s:%s", shiftedLeft, overflow, shiftedRight, discarded)
}

func main() {
	f, err := os.CreateTemp("", "golean-vector-shift-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, strconv.IntSize, c.N, c.X, c.Shift)
		}
		for i, got := range check.LeanRows("godiff-math-big-vector-shift", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c)
			if got != c.Want {
				log.Fatalf("%s %+v: Lean %q", label, c, got)
			}
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d vector shift rows\n", label, len(rows))
	}
	const width = strconv.IntSize
	var fixed []input
	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 15, 16} {
		bound := new(big.Int).Lsh(big.NewInt(1), uint(n*width))
		mask := new(big.Int).Sub(bound, big.NewInt(1))
		values := []*big.Int{new(big.Int), big.NewInt(1), mask, new(big.Int).Rsh(mask, 1)}
		for _, x := range values {
			for shift := range width {
				fixed = append(fixed, input{n, shift, new(big.Int).Mod(x, bound).String(), ""})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				n := r.Intn(17)
				bound := new(big.Int).Lsh(big.NewInt(1), uint(n*width))
				x := new(big.Int).Rand(r, bound)
				if i%7 == 0 {
					x.And(x, new(big.Int).Lsh(big.NewInt(1), uint(r.Intn(max(1, n*width)))))
				}
				rows[i] = input{n, r.Intn(width), x.String(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_VECTOR_SHIFT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanVectorShift", "difftest/math/big/vector-shift/testdata/shift_test.go"))
}
