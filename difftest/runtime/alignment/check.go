package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/bits"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, A uint64
	Want string
}

func expected(n, a, mask uint64) string {
	upper := new(big.Int).SetUint64(n)
	delta := new(big.Int).SetUint64(a)
	delta.Sub(delta, big.NewInt(1))
	upper.Add(upper, delta)
	upper.AndNot(upper, delta)
	upper.And(upper, new(big.Int).SetUint64(mask))
	return fmt.Sprintf("%s|%t", upper, bits.OnesCount64(a) <= 1)
}

func main() {
	file, err := os.CreateTemp("", "golean-runtime-alignment-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	for _, width := range []int{32, 64} {
		mask := ^uint64(0) >> (64 - width)
		compare := func(label string, cases []fixture) {
			var input bytes.Buffer
			for _, c := range cases {
				fmt.Fprintln(&input, width, c.N, c.A)
			}
			for i, modeled := range check.LeanRows("godiff-runtime-alignment", len(cases), &input) {
				c := cases[i]
				c.Want = expected(c.N, c.A, mask)
				if modeled != c.Want {
					log.Fatalf("%s width %d (%#x,%#x): Lean = %q, want %q", label, width, c.N, c.A, modeled, c.Want)
				}
				if width == strconv.IntSize {
					must(encoder.Encode(c))
				}
			}
			fmt.Printf("%s width %d: %d Lean cases match the integer and bit-count oracles\n", label, width, len(cases))
		}
		var fixed []fixture
		for _, a := range check.WordBoundaries(width) {
			for _, n := range check.WordBoundaries(width) {
				fixed = append(fixed, fixture{N: n, A: a})
			}
		}
		for bit := range width {
			a := uint64(1) << bit
			for _, n := range []uint64{0, a - 1, a, a + 1, mask - a + 1, mask} {
				fixed = append(fixed, fixture{N: n, A: a},
					fixture{N: n, A: (a | a<<1) & mask})
			}
		}
		compare("boundaries", fixed)
		for _, seed := range []int64{17, 2718, 65537} {
			rng := rand.New(rand.NewSource(seed))
			cases := make([]fixture, 20_000)
			for i := range cases {
				a := rng.Uint64() & mask
				if i%3 == 0 {
					a = uint64(1) << rng.Intn(width)
				}
				cases[i] = fixture{N: rng.Uint64() & mask, A: a}
			}
			compare(fmt.Sprintf("seed=%d", seed), cases)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_ALIGNMENT", file.Name()))
	const data = "difftest/runtime/alignment/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAlignment", data+"export_test.go", data+"alignment_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
