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
	Operation, Form, Negative, Exp, XPrec, XMode, ZPrec, ZMode, Alias int
	Significand, Want                                                 string
}

func main() {
	file, err := os.CreateTemp("", "golean-float-sqrt-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, row.Operation, row.Form, row.Negative, row.Significand, row.Exp, row.XPrec, row.XMode, row.ZPrec, row.ZMode, row.Alias)
		}
		for i, got := range check.LeanRows("godiff-math-big-float-sqrt", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Float square root rows\n", label, len(rows))
	}

	var fixed []fixture
	for _, sig := range []int64{1, 2, 3, 4, 5, 7, 8, 9, 15, 17, 65} {
		for _, exp := range []int{-129, -9, -2, -1, 0, 1, 2, 53, 128} {
			for mode := range 6 {
				for _, precision := range []int{0, 1, 2, 3, 20, 21, 22, 53, 54, 106, 107, 256} {
					row := fixture{Form: 1, Significand: big.NewInt(sig).String(), Exp: exp, XPrec: 67, XMode: mode, ZPrec: precision, ZMode: (mode + 1) % 6}
					fixed = append(fixed, row)
					if precision != 0 {
						row.Operation = 1
						row.Exp = exp%2 - big.NewInt(sig).BitLen()
						fixed = append(fixed, row)
					}
				}
			}
		}
	}
	for _, form := range []int{0, 2} {
		for neg := range 2 {
			for mode := range 6 {
				fixed = append(fixed, fixture{Form: form, Negative: neg, Significand: "0", XPrec: 73, XMode: mode, ZMode: (mode + 2) % 6})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				raw := make([]byte, 1+rng.Intn(48))
				_, err := rng.Read(raw)
				must(err)
				sig := new(big.Int).SetBytes(raw)
				if sig.Sign() == 0 {
					sig.SetInt64(1)
				}
				row := fixture{Form: 1, Significand: sig.String(), Exp: rng.Intn(401) - 200, XPrec: sig.BitLen() + rng.Intn(21), XMode: rng.Intn(6), ZPrec: rng.Intn(350) + 1, ZMode: rng.Intn(6)}
				if i%2 == 0 {
					row.Operation = 1
					row.Exp = rng.Intn(3) - 1 - sig.BitLen()
				}
				if row.Operation == 0 && i%7 == 0 {
					row.Negative = 1
				}
				if row.Operation == 0 && i%9 == 0 {
					row.ZPrec = 0
				}
				if i%13 == 0 {
					row.Alias = 1
				}
				rows[i] = row
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_SQRT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatSqrt", "difftest/math/big/float-sqrt/testdata/sqrt_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
