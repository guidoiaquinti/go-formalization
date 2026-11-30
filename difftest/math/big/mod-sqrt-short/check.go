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
	Branch     int
	X, P, Want string
	Square     bool
}

func main() {
	file, err := os.CreateTemp("", "golean-mod-sqrt-short-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, row.Branch, row.X, row.P)
		}
		for i, got := range check.LeanRows("godiff-math-big-mod-sqrt-short", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d short modular square root rows\n", label, len(rows))
	}

	type modulus struct {
		value  *big.Int
		branch int
		prime  bool
	}
	integer := func(s string) *big.Int {
		v, ok := new(big.Int).SetString(s, 10)
		if !ok {
			log.Fatalf("invalid modulus %q", s)
		}
		return v
	}
	moduli := []modulus{
		{integer("3"), 0, true}, {integer("7"), 0, true}, {integer("11"), 0, true},
		{integer("27"), 0, false}, {integer("1152921504606846975"), 0, false},
		{integer("2305843009213693951"), 0, true},
		{integer("170141183460469231731687303715884105727"), 0, true},
		{integer("5"), 1, true}, {integer("13"), 1, true}, {integer("21"), 1, false},
		{integer("29"), 1, true}, {integer("18446744073709551557"), 1, true},
		{integer("57896044618658097711785492504343953926634992332820282019728792003956564819949"), 1, true},
	}
	var fixed []fixture
	for _, p := range moduli {
		for i := int64(-96); i <= 96; i++ {
			x := big.NewInt(i)
			square := p.prime && i%2 == 0
			if square {
				x.Mul(x, x)
				x.Sub(x, p.value)
			}
			fixed = append(fixed, fixture{Branch: p.branch, X: x.String(), P: p.value.String(), Square: square})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				p := moduli[rng.Intn(len(moduli))]
				raw := make([]byte, rng.Intn(65))
				_, err := rng.Read(raw)
				must(err)
				x := new(big.Int).SetBytes(raw)
				square := p.prime && i%2 == 0
				if square {
					x.Mul(x, x).Mod(x, p.value)
				}
				if i%3 == 0 {
					x.Sub(x, p.value)
				}
				rows[i] = fixture{Branch: p.branch, X: x.String(), P: p.value.String(), Square: square}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_MOD_SQRT_SHORT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanModSqrtShort", "difftest/math/big/mod-sqrt-short/testdata/sqrt_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
