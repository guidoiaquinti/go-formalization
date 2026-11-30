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
	Width int
	X, Y  uint64
	Want  string
}

func expected(width int, x, y uint64) string {
	var union, intersection uint64
	for i := range width {
		a, b := x%2, y%2
		if a+b >= 1 {
			union += uint64(1) << i
		}
		if a+b == 2 {
			intersection += uint64(1) << i
		}
		x /= 2
		y /= 2
	}
	return fmt.Sprintf("%d|%d", union, intersection)
}

func main() {
	file, err := os.CreateTemp("", "golean-runtime-float-logic-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	for _, width := range []int{32, 64} {
		compare := func(label string, cases []fixture) {
			var input bytes.Buffer
			for i := range cases {
				c := &cases[i]
				c.Width = width
				c.Want = expected(width, c.X, c.Y)
				must(enc.Encode(c))
				fmt.Fprintln(&input, width, c.X, c.Y)
			}
			for i, got := range check.LeanRows("godiff-runtime-float-logic", len(cases), &input) {
				if c := cases[i]; got != c.Want {
					log.Fatalf("%s width %d (%016x,%016x): Lean = %q, want %q", label, width, c.X, c.Y, got, c.Want)
				}
			}
			fmt.Printf("%s width %d: %d pairs match per-bit oracle\n", label, width, len(cases))
		}
		mask := ^uint64(0) >> (64 - width)
		sign := uint64(1) << (width - 1)
		boundaries := append(check.WordBoundaries(width), sign, mask, mask>>1)
		if width == 32 {
			boundaries = append(boundaries, 0x007fffff, 0x7f800000, 0xff800000, 0x7f800001, 0x7fc00000)
		} else {
			boundaries = append(boundaries, 0x000fffffffffffff, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff0000000000001, 0x7ff8000000000000)
		}
		var fixed []fixture
		for _, x := range boundaries {
			for _, y := range boundaries {
				fixed = append(fixed, fixture{X: x, Y: y})
			}
		}
		compare("boundaries", fixed)
		for _, seed := range []int64{17, 2718, 65537} {
			rng := rand.New(rand.NewSource(seed))
			cases := make([]fixture, 20_000)
			for i := range cases {
				cases[i] = fixture{X: rng.Uint64() & mask, Y: rng.Uint64() & mask}
			}
			compare(fmt.Sprintf("seed=%d", seed), cases)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_FLOAT_LOGIC", file.Name()))
	const data = "difftest/runtime/float-logic/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanFloatLogic", data+"export_test.go", data+"logic_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
