package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expectedLimit(offset, length int64) int64 {
	if length >= 0 {
		if offset > math.MaxInt64-length {
			return math.MaxInt64
		}
		return offset + length
	}
	// The guard's subtraction wraps to a negative threshold.
	threshold := math.MinInt64 + (-(length + 1))
	if offset > threshold {
		return math.MaxInt64
	}
	return int64(uint64(offset) + uint64(length))
}

func run() error {
	var input, goInput strings.Builder
	var rows []string
	record := func(tag int, offset, length int64) {
		limit := expectedLimit(offset, length)
		size := int64(uint64(limit) - uint64(offset))
		fmt.Fprintf(&input, "%d %d %d\n", tag, offset, length)
		fmt.Fprintf(&goInput, "%d %d %d %d %d\n", tag, offset, length, limit, size)
		rows = append(rows, fmt.Sprintf("%d %d %d %d %d | %d | %d %d %d", tag, offset, offset, limit, length, size, tag, offset, length))
	}
	boundaries := []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, math.MaxInt64 - 1, math.MaxInt64}
	for tag := range 3 {
		for _, offset := range boundaries {
			for _, length := range boundaries {
				record(tag, offset, length)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			record(random.IntN(3), int64(random.Uint64()), int64(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-io-new-section-reader", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	dir, err := os.MkdirTemp("", "golean-new-section-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_SECTION_READER_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_SECTION_READER_INPUT")
	const fixture = "difftest/io/new-section-reader/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanNewSectionReader", fixture+"export_test.go", fixture+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d shared NewSectionReader, Size and Outer profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
