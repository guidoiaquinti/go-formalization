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
	temp, err := os.MkdirTemp("", "golean-crc64-slicing-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_CRC64_SLICING_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_CRC64_SLICING_ROWS")
	const fixture = "difftest/hash/crc64/slicing/testdata/slicing_test.go"
	if err := check.TestInPackage("hash/crc64", "TestGoLeanCrc64Slicing", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 29
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != count {
		return fmt.Errorf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	var expected []string
	for _, row := range rows {
		args, result, ok := strings.Cut(row, "|")
		if !ok {
			return fmt.Errorf("invalid Go fixture row %q", row)
		}
		if args != "0" {
			input.WriteString("1 ")
		}
		fmt.Fprintln(&input, args)
		expected = append(expected, result)
	}
	for i, got := range check.LeanRows("godiff-crc64-slicing", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Println("Go and Lean agreed on 57,344 arbitrary-table and 4,096 predefined slicing entries")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
