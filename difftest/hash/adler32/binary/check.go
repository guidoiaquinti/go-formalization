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
	temp, err := os.MkdirTemp("", "golean-adler32-binary-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_ADLER32_BINARY_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_ADLER32_BINARY_ROWS")
	const fixture = "difftest/hash/adler32/binary/testdata/binary_test.go"
	if err := check.TestInPackage("hash/adler32", "TestGoLeanAdler32Binary", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 51012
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
		fmt.Fprintln(&input, args)
		expected = append(expected, result)
	}
	for i, got := range check.LeanRows("godiff-adler32-binary", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Println("Go and Lean agreed on 51,012 Adler-32 binary and allocation profiles")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
