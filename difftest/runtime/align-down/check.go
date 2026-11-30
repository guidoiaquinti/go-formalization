package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type pair struct{ n, a uint64 }

func expected(width int, c pair) uint64 {
	if c.a == 0 {
		return 0
	}
	cleared := c.a - 1
	var result uint64
	for i := range width {
		if c.n%2 == 1 && cleared%2 == 0 {
			result += uint64(1) << i
		}
		c.n /= 2
		cleared /= 2
	}
	return result
}

func main() {
	file, err := os.CreateTemp("", "golean-runtime-align-down-*.json")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := json.NewEncoder(writer)
	compare := func(width int, label string, cases []pair) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, width, c.n, c.a)
		}
		for i, row := range check.LeanRows("godiff-runtime-align-down", len(cases), &input) {
			c := cases[i]
			want := expected(width, c)
			if row != strconv.FormatUint(want, 10) {
				log.Fatalf("%s width=%d (%#x, %#x): Lean = %q, want %#x", label, width, c.n, c.a, row, want)
			}
			if width == strconv.IntSize {
				must(encoder.Encode(struct{ N, A, Want uint64 }{c.n, c.a, want}))
			}
		}
		fmt.Printf("%s width=%d: %d Lean results match the bit oracle\n", label, width, len(cases))
	}
	for _, width := range []int{32, 64} {
		mask := ^uint64(0) >> (64 - width)
		words := check.WordBoundaries(width)
		var edges []pair
		for _, n := range words {
			for _, a := range words {
				edges = append(edges, pair{n, a})
			}
		}
		for i := range width {
			a := uint64(1) << i
			edges = append(edges, pair{a - 1, a}, pair{a, a}, pair{a + 1, a}, pair{mask, a})
		}
		compare(width, "boundaries", edges)
		for _, seed := range []int64{17, 2718, 65537} {
			rng := rand.New(rand.NewSource(seed))
			cases := make([]pair, 20_000)
			for i := range cases {
				a := rng.Uint64() & mask
				if i%3 == 0 {
					a = uint64(1) << rng.Intn(width)
				}
				cases[i] = pair{rng.Uint64() & mask, a}
			}
			compare(width, fmt.Sprintf("seed=%d", seed), cases)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_ALIGN_DOWN", file.Name()))
	const data = "difftest/runtime/align-down/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAlignDown", data+"export_test.go", data+"align_down_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
