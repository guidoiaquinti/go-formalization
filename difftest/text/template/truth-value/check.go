package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	dir, err := os.MkdirTemp("", "golean-template-truth-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rows")
	if err := os.Setenv("GOLEAN_TEMPLATE_TRUTH_ROWS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TEMPLATE_TRUTH_ROWS")
	const fixture = "difftest/text/template/truth-value/testdata/truth_test.go"
	if err := check.TestInPackage("text/template", "TestGoLeanTruthValue", fixture); err != nil {
		return err
	}
	rows, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	var input strings.Builder
	var expected []string
	scan := bufio.NewScanner(bytes.NewReader(rows))
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		if len(fields) != 4 {
			return fmt.Errorf("invalid Go truth row %q", scan.Text())
		}
		fmt.Fprintln(&input, fields[0], fields[1])
		expected = append(expected, fields[2]+" true "+fields[3]+" true")
	}
	if err := scan.Err(); err != nil {
		return err
	}
	const wantRows = 114264
	if len(expected) != wantRows {
		return fmt.Errorf("got %d Go rows, want %d", len(expected), wantRows)
	}
	for i, got := range check.LeanRows("godiff-text-template-truth-value", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Go and Lean truth results matched on %d reflection profiles (PCG seeds 17, 103, 2027, stream 0)\n", len(expected))
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
