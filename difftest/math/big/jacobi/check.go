package main

import (
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	x, y    *big.Int
	factors []int64
}

func oracle(test row) string {
	if test.y.Bit(0) == 0 {
		return "panic:big: invalid 2nd argument to Int.Jacobi: need odd integer but got " + test.y.String()
	}
	value := 1
	if test.x.Sign() < 0 && test.y.Sign() < 0 {
		value = -1
	}
	for _, factor := range test.factors {
		prime := big.NewInt(factor)
		power := new(big.Int).Exp(test.x, big.NewInt((factor-1)/2), prime).Int64()
		switch power {
		case 0:
			return "0"
		case 1:
		default:
			if power != factor-1 {
				log.Fatalf("oracle factor %d yielded %d", factor, power)
			}
			value = -value
		}
	}
	return strconv.Itoa(value)
}

func native(x, y *big.Int) (answer string) {
	defer func() {
		if fault := recover(); fault != nil {
			message, ok := fault.(string)
			if !ok {
				panic(fault)
			}
			answer = "panic:" + message
		}
	}()
	return strconv.Itoa(big.Jacobi(x, y))
}

func compare(label string, rows []row) {
	var input strings.Builder
	for _, test := range rows {
		fmt.Fprintln(&input, test.x, test.y)
	}
	for i, got := range check.LeanRows("godiff-math-big-jacobi", len(rows), strings.NewReader(input.String())) {
		test := rows[i]
		beforeX, beforeY := test.x.String(), test.y.String()
		want := oracle(test)
		if actual := native(test.x, test.y); actual != want || got != want {
			log.Fatalf("%s (%s,%s): Go %q Lean %q oracle %q", label, beforeX, beforeY, actual, got, want)
		}
		if test.x.String() != beforeX || test.y.String() != beforeY {
			log.Fatalf("%s: Jacobi changed operands", label)
		}
	}
	fmt.Printf("%s: %d Jacobi cases\n", label, len(rows))
}

func factorize(n int64) []int64 {
	if n < 0 {
		n = -n
	}
	var factors []int64
	for divisor := int64(3); divisor <= n/divisor; divisor += 2 {
		for n%divisor == 0 {
			factors = append(factors, divisor)
			n /= divisor
		}
	}
	if n > 1 {
		factors = append(factors, n)
	}
	return factors
}

func main() {
	var fixed []row
	for x := int64(-32); x <= 32; x++ {
		for y := int64(-33); y <= 33; y++ {
			var factors []int64
			if y%2 != 0 {
				factors = factorize(y)
			}
			fixed = append(fixed, row{big.NewInt(x), big.NewInt(y), factors})
		}
	}
	compare("fixed", fixed)
	primes := []int64{3, 5, 7, 11, 17, 29, 37, 257, 65537, 2147483647}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				x := big.NewInt(int64(random.Uint64()))
				x.Lsh(x, uint(random.Intn(192)))
				y := big.NewInt(1)
				factors := make([]int64, random.Intn(12))
				for j := range factors {
					factors[j] = primes[random.Intn(len(primes))]
					y.Mul(y, big.NewInt(factors[j]))
				}
				if i%5 == 0 {
					y.Lsh(y, 1)
				}
				if i%3 == 0 {
					x.Add(x, big.NewInt(int64(random.Uint64())))
				}
				if i%2 == 0 {
					y.Neg(y)
				}
				rows[i] = row{x, y, factors}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
