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
	X, P, Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-mod-sqrt-tonelli-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, row.Operation, row.X, row.P)
		}
		for i, got := range check.LeanRows("godiff-math-big-mod-sqrt-tonelli", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d modular square root rows\n", label, len(rows))
	}

	positivePrimes := []string{"3", "5", "7", "13", "17", "41", "97", "193", "257", "12289", "65537", "18446744069414584321", "170141183460469231731687303715884105727"}
	var primes []*big.Int
	for _, text := range positivePrimes {
		p, ok := new(big.Int).SetString(text, 10)
		if !ok {
			log.Fatalf("invalid prime %q", text)
		}
		primes = append(primes, p)
	}
	var fixed []fixture
	for _, p := range primes {
		for n := int64(-96); n <= 96; n++ {
			x := big.NewInt(n)
			fixed = append(fixed, fixture{X: x.String(), P: p.String()})
			if big.Jacobi(x, p) == 1 {
				fixed = append(fixed, fixture{Operation: 1, X: x.String(), P: p.String()})
			}
		}
	}
	for _, p := range []string{"0", "2", "4", "-2", "-4", "18446744073709551616"} {
		for n := int64(-4); n <= 4; n++ {
			fixed = append(fixed, fixture{X: big.NewInt(n).String(), P: p})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			var rows []fixture
			for i := range 5000 {
				p := primes[rng.Intn(len(primes))]
				raw := make([]byte, rng.Intn(41))
				_, err := rng.Read(raw)
				must(err)
				x := new(big.Int).SetBytes(raw)
				if i%2 == 0 {
					x.Mul(x, x).Mod(x, p)
				}
				if i%3 == 0 {
					x.Sub(x, p)
				}
				op := 0
				if i%4 == 0 && big.Jacobi(x, p) == 1 {
					op = 1
				}
				rows = append(rows, fixture{Operation: op, X: x.String(), P: p.String()})
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_MOD_SQRT_TONELLI", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanModSqrtTonelli", "difftest/math/big/mod-sqrt-tonelli/testdata/sqrt_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
