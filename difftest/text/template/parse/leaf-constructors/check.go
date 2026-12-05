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
	temp, err := os.MkdirTemp("", "golean-template-parse-leaf-constructors-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_TEMPLATE_PARSE_LEAF_CONSTRUCTORS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TEMPLATE_PARSE_LEAF_CONSTRUCTORS")
	const fixture = "difftest/text/template/parse/leaf-constructors/testdata/leaf_constructors_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanLeafConstructors", fixture); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const count = 5 * (294 + 51_000)
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != count {
		return fmt.Errorf("got %d Go rows, want %d", len(rows), count)
	}
	var input strings.Builder
	var expected []string
	for _, row := range rows {
		args, result, ok := strings.Cut(row, "@")
		if !ok {
			return fmt.Errorf("invalid Go fixture row %q", row)
		}
		fmt.Fprintln(&input, args)
		expected = append(expected, result)
	}
	for i, got := range check.LeanRows("godiff-text-template-parse-leaf-constructors", count, strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("fixture %q: Lean returned %q", rows[i], got)
		}
	}
	fmt.Println("Go and Lean agreed on 256,470 leaf constructor rows, 51,294 per constructor (PCG seeds 17, 103, 2027, stream 0)")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
