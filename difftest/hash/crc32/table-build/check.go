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
	tmp, err := os.MkdirTemp("", "golean-crc32-table-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "rows")
	if err := os.Setenv("GOLEAN_CRC32_TABLE_BUILD_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_CRC32_TABLE_BUILD_ROWS")
	const fixture = "difftest/hash/crc32/table-build/testdata/table_test.go"
	if err := check.TestInPackage("hash/crc32", "TestGoLeanCRC32TableBuild", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 206
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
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
	for i, got := range check.LeanRows("godiff-crc32-table-build", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			args, _, _ := strings.Cut(rows[i], "|")
			return fmt.Errorf("Go and Lean disagree for table fixture %q", args)
		}
	}
	fmt.Println("Go and Lean agreed on the nil destination, 52,480 populated entries and 419,840 slicing entries")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
