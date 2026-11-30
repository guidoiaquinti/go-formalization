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
	Operation                  int
	Mode                       bool
	A, B, U0, U1, V0, V1, Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-gcd-updates-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			mode := 0
			if row.Mode {
				mode = 1
			}
			fmt.Fprintln(&input, row.Operation, mode, row.A, row.B, row.U0, row.U1, row.V0, row.V1)
		}
		for i, got := range check.LeanRows("godiff-math-big-gcd-updates", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d GCD update rows\n", label, len(rows))
	}
	wordMax := uint64(^uint(0))
	values := []string{"-18446744073709551616", "-17", "-4", "-1", "0", "1", "5", "17", "18446744073709551617"}
	words := []string{"0", "1", "2", "17", strconv.FormatUint(wordMax-1, 10), strconv.FormatUint(wordMax, 10)}
	var fixed []fixture
	for _, a := range values {
		for _, b := range values {
			for _, mode := range []bool{false, true} {
				for i, u0 := range values {
					fixed = append(fixed, fixture{Mode: mode, A: a, B: b, U0: u0, U1: values[len(values)-i-1], V0: "0", V1: "0"})
				}
				for i, u0 := range words {
					for j, u1 := range words {
						fixed = append(fixed, fixture{Operation: 1, Mode: mode, A: a, B: b, U0: u0, U1: u1, V0: words[(i+j)%len(words)], V1: words[(i+2*j)%len(words)]})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		integer := func() string {
			bytes := make([]byte, rng.Intn(65))
			_, err := rng.Read(bytes)
			must(err)
			value := new(big.Int).SetBytes(bytes)
			if rng.Intn(2) == 0 {
				value.Neg(value)
			}
			return value.String()
		}
		word := func() string { return strconv.FormatUint(rng.Uint64()&wordMax, 10) }
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				row := fixture{Mode: rng.Intn(2) == 0, A: integer(), B: integer()}
				if i%2 == 0 {
					row.U0, row.U1, row.V0, row.V1 = integer(), integer(), "0", "0"
				} else {
					row.Operation = 1
					row.U0, row.U1, row.V0, row.V1 = word(), word(), word(), word()
				}
				rows[i] = row
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_GCD_UPDATES", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanGCDUpdates", "difftest/math/big/gcd-updates/testdata/updates_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
