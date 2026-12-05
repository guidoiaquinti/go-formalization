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
	tmp, err := os.MkdirTemp("", "golean-crc32-slicing-update-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "rows")
	if err := os.Setenv("GOLEAN_CRC32_SLICING_UPDATE_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_CRC32_SLICING_UPDATE_ROWS")
	const fixture = "difftest/hash/crc32/slicing-update/testdata/update_test.go"
	if err := check.TestInPackage("hash/crc32", "TestGoLeanCRC32SlicingUpdate", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	const count = 51_000 + 15*6 + 4
	if len(rows) != count {
		return fmt.Errorf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	expected := make([]string, 0, count)
	for _, row := range rows {
		args, result, ok := strings.Cut(row, "|")
		if !ok {
			return fmt.Errorf("invalid Go row %q", args)
		}
		fmt.Fprintln(&input, args)
		expected = append(expected, result)
	}
	for i, got := range check.LeanRows("godiff-crc32-slicing-update", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Printf("Go and Lean agreed on %d slicing update profiles\n", count)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
