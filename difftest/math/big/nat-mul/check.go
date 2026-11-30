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
	Z, X, Y, Want              string
	M, N, Cap, Len, Nil, Alias int
	Scalar, Carry              uint64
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

func bound(words int) *big.Int {
	return new(big.Int).Lsh(big.NewInt(1), uint(words*strconv.IntSize))
}

func modelMagnitude(wire string) *big.Int {
	parts := strings.Split(wire, ":")
	length, err := strconv.Atoi(parts[0])
	must(err)
	return new(big.Int).Mod(parse(parts[4]), bound(length))
}

func product(x, y *big.Int) *big.Int {
	answer := new(big.Int)
	for i := 0; i < y.BitLen(); i++ {
		if y.Bit(i) != 0 {
			answer.Add(answer, new(big.Int).Lsh(x, uint(i)))
		}
	}
	return answer
}

func oracle(c input, result string) {
	parts := strings.Split(result, "|")
	x, y := parse(c.X), parse(c.Y)
	sq, mul := product(x, x), product(x, y)
	scaled := product(x, new(big.Int).SetUint64(c.Scalar))
	scaled.Add(scaled, new(big.Int).SetUint64(c.Carry))
	for i, want := range []*big.Int{mul, sq, scaled, mul, sq} {
		got := new(big.Int)
		if i < 3 {
			got = modelMagnitude(parts[i])
		} else {
			got = parse(parts[i])
		}
		if got.Cmp(want) != 0 {
			log.Fatalf("operation %d mismatch for %+v", i, c)
		}
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-mul-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	const width = strconv.IntSize
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, width, c.Z, c.Cap, c.Len, c.Nil, c.X, c.M, c.Y, c.N, c.Scalar, c.Carry, c.Alias)
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-mul", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			oracle(c, got)
			c.Want = got
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d natural multiplication cases\n", label, len(rows))
	}
	makeInput := func(x, y *big.Int, cap, length, aliased int, scalar, carry uint64) input {
		wordCount := func(n *big.Int) int { return (n.BitLen() + width - 1) / width }
		m, n := wordCount(x), wordCount(y)
		z := new(big.Int).Sub(bound(cap), big.NewInt(1))
		if aliased != 0 {
			operand := x
			words := m
			if aliased == 2 {
				operand, words = y, n
			}
			cap = max(cap, words, 1)
			z.Sub(bound(cap), bound(words)).Add(z, operand)
		}
		nilFlag := 0
		if cap == 0 && carry == 0 {
			nilFlag = 1
		}
		return input{Z: z.String(), X: x.String(), Y: y.String(), M: m, N: n, Cap: cap, Len: length, Nil: nilFlag, Alias: aliased, Scalar: scalar, Carry: carry}
	}
	maxWord := uint64(^uint(0))
	var fixed []input
	for _, n := range []int{0, 1, 2, 3, 11, 12, 13, 39, 40, 41, 79, 80, 81} {
		x := new(big.Int).Sub(bound(n), big.NewInt(1))
		for _, m := range []int{0, 1, n, max(0, n-1), n + 1} {
			y := new(big.Int).Sub(bound(m), big.NewInt(1))
			for alias := range 3 {
				for _, cap := range []int{0, n + m + 1} {
					fixed = append(fixed, makeInput(x, y, cap, 0, alias, maxWord, uint64(alias)*maxWord&maxWord))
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
				x := new(big.Int).Rand(r, bound(1+r.Intn(4)))
				if x.Sign() == 0 {
					x.SetInt64(1)
				}
				y := new(big.Int).Rand(r, bound(r.Intn(5)))
				cap := r.Intn(9)
				scalar := r.Uint64() & maxWord
				if i%7 == 0 {
					scalar = 0
				}
				rows[i] = makeInput(x, y, cap, r.Intn(cap+1), r.Intn(3), scalar, r.Uint64()&maxWord)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_MUL", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatMul", "difftest/math/big/nat-mul/testdata/mul_test.go"))
}
