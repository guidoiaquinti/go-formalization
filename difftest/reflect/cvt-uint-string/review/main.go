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
	dir, err := os.MkdirTemp("", "golean-reflect-cvt-uint-string-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rows")
	if err := os.Setenv("GOLEAN_REVIEW_CVT_UINT_STRING", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_REVIEW_CVT_UINT_STRING")
	const fixture = "difftest/reflect/cvt-uint-string/review/testdata/"
	if err := check.TestInPackage("reflect", "TestGoLeanReviewCvtUintString",
		"difftest/reflect/cvt-uint-string/testdata/bridge_test.go", fixture+"review_test.go"); err != nil {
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
	if len(rows) != 10 {
		return fmt.Errorf("got %d profiles, want 10", len(rows))
	}
	for i, got := range check.LeanRows("godiff-reflect-cvt-uint-string", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d independent reflect.cvtUintString controls.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
