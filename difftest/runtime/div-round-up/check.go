package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	N, A uintptr
	Want string
}

func expected(n, a uintptr) string {
	if a == 0 {
		return "divide-by-zero"
	}
	value := new(big.Int).SetUint64(uint64(n))
	divisor := new(big.Int).SetUint64(uint64(a))
	value.Add(value, divisor)
	value.Sub(value, big.NewInt(1))
	mask := new(big.Int).SetUint64(uint64(^uintptr(0)))
	value.And(value, mask)
	return value.Quo(value, divisor).String()
}

func makeInput(n, a uintptr) input {
	return input{n, a, expected(n, a)}
}

func main() {
	file, err := os.CreateTemp("", "golean-runtime-div-round-up-*.json")
	must(err)
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	compare := func(label string, inputs []input) {
		var rows bytes.Buffer
		for _, c := range inputs {
			must(encoder.Encode(c))
			fmt.Fprintln(&rows, strconv.IntSize, c.N, c.A)
		}
		for i, row := range check.LeanRows("godiff-runtime-div-round-up", len(inputs), &rows) {
			c := inputs[i]
			if row != c.Want {
				log.Fatalf("%s (%d, %d): Lean = %q, want %q", label, c.N, c.A, row, c.Want)
			}
		}
		fmt.Printf("%s: %d Lean results match the widened oracle\n", label, len(inputs))
	}
	var edges []input
	for _, a := range check.WordBoundaries(strconv.IntSize) {
		for _, n := range check.WordBoundaries(strconv.IntSize) {
			edges = append(edges, makeInput(uintptr(n), uintptr(a)))
		}
		if a != 0 {
			start := ^uintptr(0) - uintptr(a) + 1
			edges = append(edges, makeInput(start, uintptr(a)), makeInput(start+1, uintptr(a)))
		}
	}
	compare("boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]input, 20_000)
		for i := range cases {
			a := uintptr(rng.Uint64())
			if i%4 == 0 {
				a = uintptr(1) << (i % strconv.IntSize)
			}
			cases[i] = makeInput(uintptr(rng.Uint64()), a)
		}
		compare(fmt.Sprintf("seed=%d", seed), cases)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_DIV_ROUND_UP", file.Name()))
	const fixture = "difftest/runtime/div-round-up/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanDivRoundUp",
		fixture+"export_test.go", fixture+"div_round_up_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
