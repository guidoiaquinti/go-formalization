package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/runtime-rand/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalRuntimeRand", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	appendCase := func(word uint64) {
		fmt.Fprintln(&input, word)
		expected = append(expected, strconv.FormatUint(word, 10))
	}
	for _, word := range []uint64{0, 1, 1<<32 - 1, 1 << 32, 1 << 63, math.MaxUint64 - 1, math.MaxUint64} {
		appendCase(word)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.Uint64())
		}
	}
	for i, got := range check.LeanRows("godiff-internal-sync-runtime-rand", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Go link identity and 60,007 live draws checked; %d supplied Lean words matched\n", len(expected))
}
