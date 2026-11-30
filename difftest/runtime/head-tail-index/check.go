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
	H, T        uint32
	X, Old, New uint64
	Want        string
}

const radix = uint64(1) << 32

func expected(c fixture) string {
	packed := uint64(c.H)*radix + uint64(c.T)
	hi, lo := c.X/radix, c.X%radix
	success, after := c.X == c.Old, c.X
	if success {
		after = c.New
	}
	increased := ((hi+1)%radix)*radix + lo
	decreased := ((hi+radix-1)%radix)*radix + lo
	return fmt.Sprintf("%d|%d|%d|%d,%d|%d|%t,%d|%d|%d|0", packed, hi, lo, hi, lo, c.X, success, after, increased, decreased)
}

func main() {
	file, err := os.CreateTemp("", "golean-head-tail-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for i := range cases {
			c := &cases[i]
			c.Want = expected(*c)
			must(enc.Encode(c))
			fmt.Fprintln(&input, c.H, c.T, c.X, c.Old, c.New)
		}
		for i, got := range check.LeanRows("godiff-runtime-head-tail-index", len(cases), &input) {
			if c := cases[i]; got != c.Want {
				log.Fatalf("%s (%+v): Lean got %q", label, c, got)
			}
		}
		fmt.Printf("%s: %d packed-index Lean receipts\n", label, len(cases))
	}
	var fixed []fixture
	for _, h := range check.WordBoundaries(32) {
		for _, t := range check.WordBoundaries(32) {
			x := t*radix + h
			new := h*radix + t
			fixed = append(fixed,
				fixture{H: uint32(h), T: uint32(t), X: x, Old: x, New: new},
				fixture{H: uint32(h), T: uint32(t), X: x, Old: x + 1, New: new})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20000)
		for i := range cases {
			x := rng.Uint64()
			old := rng.Uint64()
			if i%2 == 0 {
				old = x
			}
			cases[i] = fixture{H: rng.Uint32(), T: rng.Uint32(), X: x, Old: old, New: rng.Uint64()}
		}
		compare(fmt.Sprintf("seed=%d", seed), cases)
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_HEAD_TAIL", file.Name()))
	const data = "difftest/runtime/head-tail-index/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanHeadTailIndex", data+"export_test.go", data+"headtail_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
