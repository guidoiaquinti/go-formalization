package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/new-offset-writer/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanNewOffsetWriter", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var rows []string
	record := func(tag int, offset int64) {
		fmt.Fprintf(&input, "%d %d\n", tag, offset)
		rows = append(rows, fmt.Sprintf("%d %d %d", tag, offset, offset))
	}
	for tag := range 3 {
		for _, offset := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
			record(tag, offset)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			record(random.IntN(3), int64(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-io-new-offset-writer", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d NewOffsetWriter profiles matched in Go and Lean\n", len(rows))
}
