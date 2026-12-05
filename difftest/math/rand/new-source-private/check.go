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
	temp, err := os.MkdirTemp("", "golean-rand-new-source-private-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_RAND_NEW_SOURCE_PRIVATE_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RAND_NEW_SOURCE_PRIVATE_ROWS")
	const fixture = "difftest/math/rand/new-source-private/testdata/new_source_private_test.go"
	if err := check.TestInPackage("math/rand", "TestGoLeanNewSourcePrivate", fixture, "difftest/math/rand/new-source-private/testdata/bridge_test.go"); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 60013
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
	for i, got := range check.LeanRows("godiff-rand-new-source-private", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Printf("Go and Lean agreed on %d newSource profiles (PCG seeds 17, 2718, 65537, stream 0)\n", count)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
