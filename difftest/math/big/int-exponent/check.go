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
	X, Y, M  string
	Receiver int
	Want     string
}

func optional(v string) string {
	if v == "nil" {
		return "0 0"
	}
	return "1 " + v
}

func main() {
	file, err := os.CreateTemp("", "golean-int-exponent-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, c := range rows {
			present := 1
			if c.Receiver == 0 || c.Receiver == 2 && c.X == "nil" || c.Receiver == 3 && c.Y == "nil" || c.Receiver == 4 && c.M == "nil" {
				present = 0
			}
			fmt.Fprintln(&input, present, optional(c.X), optional(c.Y), optional(c.M))
		}
		for i, got := range check.LeanRows("godiff-math-big-int-exponent", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d signed exponent rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, x := range []string{"nil", "0", "1", "-1", "2", "-2", "3", "-3", "18446744073709551617"} {
		for _, y := range []string{"nil", "0", "1", "2", "3", "-1", "-2", "-3"} {
			for _, m := range []string{"nil", "0", "1", "-1", "2", "4", "5", "-5", "18446744073709551616", "18446744073709551619"} {
				for r := range 5 {
					fixed = append(fixed, fixture{X: x, Y: y, M: m, Receiver: r})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				x := big.NewInt(rng.Int63n(200001) - 100000)
				y := big.NewInt(rng.Int63n(61) - 30)
				m := big.NewInt(rng.Int63n(200001) - 100000)
				if i%11 == 0 {
					x.SetUint64(rng.Uint64())
					y.SetUint64(rng.Uint64())
					y.SetBit(y, 79+rng.Intn(40), 1)
					if i%2 == 0 {
						y.Neg(y)
					}
					m.SetUint64(rng.Uint64())
					m.SetBit(m, 64+rng.Intn(48), 1)
					if i%3 == 0 {
						m.Neg(m)
					}
				}
				c := fixture{X: x.String(), Y: y.String(), M: m.String(), Receiver: rng.Intn(5)}
				if i%13 == 0 && i%11 != 0 {
					c.M = "nil"
				}
				if i%17 == 0 {
					c.X = "nil"
				}
				if i%19 == 0 {
					c.Y = "nil"
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_INT_EXPONENT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntExponent", "difftest/math/big/int-exponent/testdata/exponent_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
