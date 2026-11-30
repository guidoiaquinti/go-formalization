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
	Operation           int
	Base, Modulus, Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-mod-inverse-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, row.Operation, row.Base, row.Modulus)
		}
		for i, got := range check.LeanRows("godiff-math-big-mod-inverse", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d modular inverse rows\n", label, len(rows))
	}
	var fixed []fixture
	for base := int64(-20); base <= 20; base++ {
		for modulus := int64(-20); modulus <= 20; modulus++ {
			for operation := range 3 {
				if operation == 2 && (base < 0 || modulus < 0) {
					continue
				}
				fixed = append(fixed, fixture{Operation: operation, Base: strconv.FormatInt(base, 10), Modulus: strconv.FormatInt(modulus, 10)})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		natural := func() *big.Int {
			bytes := make([]byte, rng.Intn(49))
			_, err := rng.Read(bytes)
			must(err)
			return new(big.Int).SetBytes(bytes)
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				operation := i % 3
				base, modulus := natural(), natural()
				if operation != 2 {
					if rng.Intn(2) == 0 {
						base.Neg(base)
					}
					if rng.Intn(2) == 0 {
						modulus.Neg(modulus)
					}
				}
				rows[i] = fixture{Operation: operation, Base: base.String(), Modulus: modulus.String()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_MOD_INVERSE", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanModInverse", "difftest/math/big/mod-inverse/testdata/mod_inverse_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
