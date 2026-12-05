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
	temp, err := os.MkdirTemp("", "golean-doc-import-group-starts-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_DOC_IMPORT_GROUP_STARTS_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_IMPORT_GROUP_STARTS_ROWS")
	const fixture = "difftest/go/doc/import-group-starts/testdata/import_group_starts_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanImportGroupStarts", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 60012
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
	for i, got := range check.LeanRows("godiff-doc-import-group-starts", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Printf("Go and Lean agreed on %d findImportGroupStarts and findImportGroupStarts1 profiles (PCG seeds 17, 2718, 65537, stream 0)\n", count)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
