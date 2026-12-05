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
	const dir = "difftest/internal/sync/runtime-nanotime/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalRuntimeNanotime", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	appendCase := func(reading int64) {
		fmt.Fprintln(&input, reading)
		expected = append(expected, strconv.FormatInt(reading, 10))
	}
	for _, reading := range []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, math.MaxInt64 - 1, math.MaxInt64} {
		appendCase(reading)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(int64(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-internal-sync-runtime-nanotime", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("60,007 live Go clock brackets and %d Lean signed readings passed\n", len(expected))
}
