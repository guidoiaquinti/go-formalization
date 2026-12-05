package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	temp, err := os.MkdirTemp("", "golean-rand-seed-recurrence-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_RAND_SEED_RECURRENCE_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RAND_SEED_RECURRENCE_ROWS")
	const fixture = "difftest/math/rand/seed-recurrence/testdata/seed_recurrence_test.go"
	if err := check.TestInPackage("math/rand", "TestGoLeanSeedRecurrence", fixture, "difftest/math/rand/seed-recurrence/testdata/bridge_test.go"); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 60014
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != count {
		return fmt.Errorf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	var expected []string
	for _, row := range rows {
		args, result, ok := strings.Cut(row, "~")
		if !ok {
			return fmt.Errorf("invalid Go fixture row %q", row)
		}
		fmt.Fprintln(&input, args)
		expected = append(expected, result)
	}
	for i, got := range check.LeanRows("godiff-rand-seed-recurrence", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Printf("Go and Lean agreed on %d seedrand and rngSource.Seed profiles per declaration (PCG seeds 17, 2718, 65537, stream 0)\n", count)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
