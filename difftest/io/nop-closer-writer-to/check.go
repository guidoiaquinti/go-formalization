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

func run() error {
	var input strings.Builder
	var rows []string
	record := func(writer int, count int64, tag int) {
		profile := fmt.Sprintf("%d %d %d", writer, count, tag)
		fmt.Fprintln(&input, profile)
		rows = append(rows, profile)
	}
	for writer := range 3 {
		for _, count := range []int64{0, 1, math.MaxInt64} {
			for tag := range 2 {
				record(writer, count, tag)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			record(random.IntN(3), random.Int64(), random.IntN(2))
		}
	}
	goInput := input.String()
	fmt.Fprintln(&input, "0 0 -1")
	rows = append(rows, "assertion panic")
	for i, got := range check.LeanRows("godiff-io-nop-closer-writer-to", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	dir, err := os.MkdirTemp("", "golean-nop-write-to-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(goInput), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_NOP_CLOSER_WRITE_TO_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_NOP_CLOSER_WRITE_TO_INPUT")
	const fixture = "difftest/io/nop-closer-writer-to/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanNopCloserWriteTo", fixture+"export_test.go", fixture+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d nopCloserWriterTo.WriteTo cases matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
