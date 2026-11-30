package main

import (
	"bufio"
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

type fixture struct {
	N, Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-lucas-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, row.N)
		}
		for i, got := range check.LeanRows("godiff-math-big-lucas", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lucas rows\n", label, len(rows))
	}

	fixed := make([]fixture, 0, 10032)
	for n := 0; n <= 10000; n++ {
		fixed = append(fixed, fixture{N: strconv.Itoa(n)})
	}
	for _, n := range []string{
		"1026169", "322201", "5777", "10877", "16109", "18971", "22499", "24569",
		"18446744073709551557", "18446744073709551615", "18446744073709551617",
		"170141183460469231731687303715884105727", "340282366920938463463374607431768211455",
	} {
		fixed = append(fixed, fixture{N: n})
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		natural := func(bytes int) *big.Int {
			raw := make([]byte, bytes)
			_, err := rng.Read(raw)
			must(err)
			return new(big.Int).SetBytes(raw)
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := natural(1 + rng.Intn(32))
				switch i % 5 {
				case 0:
					n.Mul(n, n)
				case 1:
					n.Mul(n, natural(1+rng.Intn(16)))
				case 2:
					n.SetBit(n, 0, 1)
				case 3:
					n.Lsh(n, uint(1+rng.Intn(64))).Sub(n, big.NewInt(1))
					n.Abs(n)
				}
				rows[i] = fixture{N: n.String()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_LUCAS", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanLucas", "difftest/math/big/lucas/testdata/lucas_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
