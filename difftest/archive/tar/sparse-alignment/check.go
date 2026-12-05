package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	dir, err := os.MkdirTemp("", "golean-go-types-sparse-alignment-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rows")
	if err := os.Setenv("GOLEAN_TAR_SPARSE_ALIGNMENT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_SPARSE_ALIGNMENT")
	const fixture = "difftest/archive/tar/sparse-alignment/testdata/"
	if err := check.TestInPackage("archive/tar", "TestGoLeanSparseAlignment",
		fixture+"alignment_test.go"); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var input strings.Builder
	var rows []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
		row, want, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("invalid Go row %q", line)
		}
		fmt.Fprintln(&input, row)
		rows = append(rows, want)
	}
	for i, got := range check.LeanRows("godiff-tar-sparse-alignment", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d archive/tar.alignSparseEntries profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
