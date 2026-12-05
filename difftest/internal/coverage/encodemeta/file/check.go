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
	temp, err := os.MkdirTemp("", "golean-encodemeta-file-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_ENCODEMETA_FILE_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_ENCODEMETA_FILE_ROWS")
	const fixture = "difftest/internal/coverage/encodemeta/file/testdata/file_test.go"
	if err := check.TestInPackage("internal/coverage/encodemeta", "TestGoLeanEncodeMetaFile", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 51009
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
	for i, got := range check.LeanRows("godiff-encodemeta-file", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Println("Go and Lean agreed on 51,009 metadata file profiles")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
