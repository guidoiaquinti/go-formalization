package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, Want     string
	Repetitions int
	ForceTwo    bool
	Public      bool
}

func main() {
	file, err := os.CreateTemp("", "golean-miller-rabin-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			flag := 0
			if row.ForceTwo {
				flag = 1
			}
			operation := 0
			if row.Public {
				operation = 1
			}
			fmt.Fprintln(&input, strconv.IntSize, operation, row.N, row.Repetitions, flag)
		}
		for i, got := range check.LeanRows("godiff-math-big-miller-rabin", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Miller–Rabin rows\n", label, len(rows))
	}

	var values []string
	for n := 0; n <= 256; n++ {
		values = append(values, strconv.Itoa(n))
	}
	values = append(values, "10877", "75077", "100127", "341", "561", "645", "1105", "1729", "2047", "1373653", "25326001",
		"2152302898747", "341550071728321", "3825123056546413051", "9223372036854775807",
		"9223372036854775809", "18446744073709551557", "18446744073709551615", "18446744073709551617",
		"170141183460469231731687303715884105727")
	var fixed []fixture
	for _, n := range values {
		for _, reps := range []int{-1, 0, 1, 2, 3, 7, 17} {
			for _, force := range []bool{false, true} {
				fixed = append(fixed, fixture{N: n, Repetitions: reps, ForceTwo: force})
			}
		}
		for _, reps := range []int{-1, 0, 1, 2, 7, math.MaxInt} {
			fixed = append(fixed, fixture{N: n, Repetitions: reps, Public: true})
			if n != "0" {
				fixed = append(fixed, fixture{N: "-" + n, Repetitions: reps, Public: true})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 10000)
			for i := range rows {
				raw := make([]byte, 1+rng.Intn(32))
				_, err := rng.Read(raw)
				must(err)
				n := new(big.Int).SetBytes(raw)
				if i%3 == 0 {
					n.SetBit(n, 0, 1)
				}
				if i%5 == 0 {
					n.Mul(n, n)
				}
				public := i >= 5000
				reps := rng.Intn(9) - 1
				if public && i%7 == 0 {
					n.Neg(n)
				}
				if public && i%19 == 0 {
					reps = math.MaxInt
				}
				rows[i] = fixture{N: n.String(), Repetitions: reps, ForceTwo: rng.Intn(2) == 0, Public: public}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_MILLER_RABIN", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanMillerRabin", "difftest/math/big/miller-rabin/testdata/miller_rabin_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
