package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	X, Y uint64
	Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-runtime-float-bits-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for i, c := range cases {
			const sign = uint64(1) << 63
			magnitude := c.X % sign
			cases[i].Want = fmt.Sprintf("%d|%d|%d|%d", c.X, c.X, magnitude, magnitude+sign*(c.Y/sign))
			must(encoder.Encode(cases[i]))
			fmt.Fprintln(&input, c.X, c.Y)
		}
		for i, modeled := range check.LeanRows("godiff-runtime-float-bits", len(cases), &input) {
			c := cases[i]
			if modeled != c.Want {
				log.Fatalf("%s (%016x, %016x): Lean = %q, want %q", label, c.X, c.Y, modeled, c.Want)
			}
		}
		fmt.Printf("%s: %d Lean binary64 pairs match the storage oracle\n", label, len(cases))
	}
	magnitudes := []uint64{0, 1, 0xfffffffffffff, 0x10000000000000, 0x3ff0000000000000,
		0x7fefffffffffffff, 0x7ff0000000000000, 0x7ff0000000000001, 0x7ff8000000000000, 0x7fffffffffffffff}
	var fixed []fixture
	for _, x := range magnitudes {
		for _, y := range magnitudes {
			for sx := range uint64(2) {
				for sy := range uint64(2) {
					fixed = append(fixed, fixture{X: x + (sx << 63), Y: y + (sy << 63)})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20_000)
		for i := range cases {
			x, y := rng.Uint64(), rng.Uint64()
			if i%3 == 0 {
				// Stress the sign, quiet flag and arbitrary payload of NaNs.
				x |= 0x7ff0000000000001
				y |= 0x7ff0000000000001
			}
			cases[i] = fixture{X: x, Y: y}
		}
		compare(fmt.Sprintf("seed=%d", seed), cases)
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_FLOAT_BITS", file.Name()))
	const data = "difftest/runtime/float-bits/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanFloatBits", data+"export_test.go", data+"floatbits_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
