package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Operation  int
	A, B, Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-gcd-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, row.Operation, row.A, row.B)
		}
		for i, got := range check.LeanRows("godiff-math-big-gcd", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d GCD rows\n", label, len(rows))
	}

	values := []string{"-18446744073709551617", "-18446744073709551616", "-30", "-21", "-1", "0", "1", "21", "30", "18446744073709551616", "18446744073709551617"}
	var fixed []fixture
	appendPair := func(a, b string, rows []fixture) []fixture {
		rows = append(rows, fixture{A: a, B: b})
		if a != "0" && b != "0" {
			rows = append(rows, fixture{Operation: 1, A: a, B: b})
		}
		return rows
	}
	for _, a := range values {
		for _, b := range values {
			fixed = appendPair(a, b, fixed)
		}
	}
	a, b := big.NewInt(1), big.NewInt(1)
	for i := range 600 {
		if i%10 == 0 {
			fixed = appendPair(a.String(), b.String(), fixed)
			fixed = appendPair(b.String(), "-"+a.String(), fixed)
		}
		a, b = b, new(big.Int).Add(a, b)
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		integer := func() *big.Int {
			raw := make([]byte, rng.Intn(81))
			_, err := rng.Read(raw)
			must(err)
			value := new(big.Int).SetBytes(raw)
			if rng.Intn(2) == 0 {
				value.Neg(value)
			}
			return value
		}
		for block := range 4 {
			var rows []fixture
			for i := range 2500 {
				a, b := integer(), integer()
				if i%4 == 0 {
					factor := integer()
					a.Mul(a, factor)
					b.Mul(b, factor)
				}
				rows = appendPair(a.String(), b.String(), rows)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_GCD", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanGCD", "difftest/math/big/gcd/testdata/gcd_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
